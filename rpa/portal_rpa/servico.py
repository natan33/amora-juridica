"""Orquestração da consulta RPA: abrir → checar captcha → preencher
→ pesquisar → checar captcha de novo → extrair movimentações.

Uma consulta por vez por portal (trava), timeout total claro e
degradação graciosa: qualquer falha vira Resultado com status e
explicação, nunca exceção para quem chamou.
"""

from __future__ import annotations

import threading
import time
from typing import Callable
from urllib.parse import urljoin, urlparse

from . import captcha, cnj, parsers
from .modelos import (
    STATUS_BLOQUEADO_CAPTCHA,
    STATUS_ERRO,
    STATUS_FORA_DE_ESCOPO,
    STATUS_NAO_ENCONTRADO,
    STATUS_OK,
    Resultado,
)
from .navegador import fabrica_padrao
from .portais import Portal, registro

_travas: dict[str, threading.Lock] = {}
_travas_mu = threading.Lock()


def _trava(portal_id: str) -> threading.Lock:
    with _travas_mu:
        return _travas.setdefault(portal_id, threading.Lock())


def _base(portal: Portal, numero_formatado: str) -> Resultado:
    return Resultado(
        ok=False,
        status=STATUS_ERRO,
        fonte=portal.fonte,
        numero_formatado=numero_formatado,
        url_consulta=portal.url_consulta,
    )


def _bloqueado(resultado: Resultado, motivo: str) -> Resultado:
    resultado.status = STATUS_BLOQUEADO_CAPTCHA
    resultado.erro = (
        "O portal exigiu verificação anti-robô (captcha) nesta "
        "consulta e este RPA não tenta passar por captcha. "
        f"Motivo detectado: {motivo}. Consulte à mão no link "
        "oficial ou use o DataJud como fonte complementar."
    )
    return resultado


def consultar(
    numero_texto: str,
    portal_id: str = "tjba-pje",
    fabrica_navegador: Callable | None = None,
    timeout_total: float = 60.0,
    aguardar_humano: Callable[[str], None] | None = None,
) -> Resultado:
    """Consulta pública. Se ``aguardar_humano`` for dado (modo
    assistido, navegador visível), ao detectar captcha o RPA pausa,
    chama o callback para a PESSOA resolver a verificação na tela e
    só então continua. Sem callback, para com bloqueado_captcha.
    O RPA nunca resolve captcha sozinho."""
    portais = registro()
    portal = portais.get(portal_id)
    if portal is None:
        r = Resultado(
            ok=False,
            status=STATUS_ERRO,
            fonte="RPA",
            numero_formatado=numero_texto,
            url_consulta="",
            erro="Portal desconhecido. Conhecidos: "
            f"{', '.join(sorted(portais))}.",
        )
        return r.finalizar()
    try:
        numero = cnj.parse(numero_texto)
    except ValueError as e:
        r = _base(portal, numero_texto)
        r.erro = str(e)
        return r.finalizar()
    r = _base(portal, numero.formatado)
    if not numero.digito_valido():
        r.erro = (
            "Esse número não passou na conferência (dígito verificador): "
            "provavelmente algum dígito foi copiado ou digitado errado. "
            "Não consultamos nenhum portal. Confira o número no "
            "documento e tente de novo."
        )
        return r.finalizar()
    if portal.escopo and (numero.justica, numero.tribunal) != portal.escopo:
        r.status = STATUS_FORA_DE_ESCOPO
        r.erro = (
            f"Este processo não é da região atendida pelo portal "
            f"{portal.nome}, então ele não vai aparecer lá — isso não "
            "quer dizer que o processo não existe. Cada tribunal tem "
            "seu portal próprio de consulta pública; a base nacional "
            "DataJud/CNJ cobre tribunais de todo o Brasil."
        )
        return r.finalizar()
    if not portal.implementado:
        r.status = STATUS_FORA_DE_ESCOPO
        r.erro = (
            f"O portal {portal.nome} já foi mapeado, mas ainda não tem "
            "adaptador automático aqui. Por enquanto, consulte à mão "
            "no link oficial. " + portal.observacao
        )
        return r.finalizar()

    trava = _trava(portal.id)
    if not trava.acquire(timeout=5):
        r.erro = "Já há uma consulta em andamento neste portal. Tente de novo em instantes."
        return r.finalizar()
    try:
        return _consultar_com_navegador(
            portal, numero, r, fabrica_navegador or fabrica_padrao(),
            timeout_total, aguardar_humano,
        ).finalizar()
    finally:
        trava.release()


def _consultar_com_navegador(portal, numero, r, fabrica, timeout_total, aguardar_humano=None):
    prazo = time.monotonic() + timeout_total

    def estourou() -> bool:
        return time.monotonic() > prazo

    def pagina_sem_captcha(nav):
        """HTML atual; se houver captcha e modo assistido, pausa
        para o humano resolver e relê uma vez. Devolve (html, motivo)."""
        pagina = nav.html()
        motivo = captcha.detectar_captcha(pagina)
        if motivo and aguardar_humano is not None:
            aguardar_humano(motivo)
            pagina = nav.html()
            motivo = captcha.detectar_captcha(pagina)
        return pagina, motivo

    try:
        with fabrica() as nav:
            nav.abrir(portal.url_consulta)
            pagina, motivo = pagina_sem_captcha(nav)
            if motivo:
                return _bloqueado(r, motivo)
            if estourou():
                r.erro = "Tempo esgotado abrindo o portal. Tente de novo."
                return r

            preenchidos = 0
            for trecho, valor in numero.trechos().items():
                seletor = portal.campos_trechos.get(trecho)
                if seletor and nav.preencher(seletor, valor):
                    preenchidos += 1
            # Todos os trechos ou o campo único: parcial pesquisaria
            # outro processo e devolveria andamento de terceiro.
            if preenchidos < len(numero.trechos()) and portal.campo_unico:
                if nav.preencher(portal.campo_unico, numero.formatado):
                    preenchidos = len(numero.trechos())
            if preenchidos < len(numero.trechos()):
                r.erro = (
                    "Não encontrei o campo do número do processo na "
                    "página; o portal pode ter mudado de layout. "
                    "Confira à mão no link oficial."
                )
                return r
            if not nav.clicar(portal.botoes_pesquisa):
                r.erro = (
                    "Preenchi o número, mas não encontrei o botão de "
                    "pesquisa; o portal pode ter mudado de layout."
                )
                return r
            if estourou():
                r.erro = "Tempo esgotado pesquisando no portal. Tente de novo."
                return r

            pagina, motivo = pagina_sem_captcha(nav)
            if motivo:
                return _bloqueado(r, motivo)
            if parsers.nao_encontrado(pagina):
                r.status = STATUS_NAO_ENCONTRADO
                r.avisos.append(
                    "Não encontramos esse processo neste portal. Isso "
                    "não quer dizer que ele não existe: pode estar em "
                    "sigilo (processo sigiloso não aparece em consulta "
                    "pública), ser de outro grau ou sistema (ex.: "
                    "Projudi, SAJ, Juizados) ou o número ter sido "
                    "digitado errado. Confira o número e, se persistir, "
                    "consulte no site oficial do tribunal ou na base "
                    "nacional DataJud/CNJ."
                )
                return r

            movimentacoes = parsers.extrair_movimentacoes(pagina)
            if not movimentacoes:
                link = parsers.link_detalhe(pagina)
                if link:
                    destino = urljoin(nav.url_atual() or portal.url_consulta, link)
                    # Só mesmo host oficial: nunca seguir link para fora.
                    if urlparse(destino).netloc == urlparse(portal.url_consulta).netloc:
                        nav.abrir(destino)
                        detalhe, motivo = pagina_sem_captcha(nav)
                        if motivo:
                            return _bloqueado(r, motivo)
                        pagina = detalhe
                        movimentacoes = parsers.extrair_movimentacoes(detalhe)
            # Integridade: a página final precisa ser deste número.
            if movimentacoes and numero.formatado not in pagina and \
                    numero.digitos not in pagina:
                r.status = STATUS_NAO_ENCONTRADO
                r.avisos.append(
                    "A página retornada não confirma o número "
                    "consultado, então não exibimos movimentações "
                    "dela. Confira à mão no link oficial."
                )
                return r
            if not movimentacoes:
                r.status = STATUS_NAO_ENCONTRADO
                r.avisos.append(
                    "A consulta respondeu, mas nenhuma movimentação "
                    "foi reconhecida na página (layout novo ou "
                    "processo sem andamentos públicos). Confira à "
                    "mão no link oficial."
                )
                return r
            r.ok = True
            r.status = STATUS_OK
            r.movimentacoes = movimentacoes
            r.avisos.append(
                "Fonte: portal do tribunal via RPA, só data/hora e "
                "nome das movimentações — sem partes, advogados ou "
                "documentos."
            )
            return r
    except Exception:  # navegador/rede: degrada, não derruba
        r.status = STATUS_ERRO
        r.erro = (
            "Não consegui consultar o portal agora. Tente de novo "
            "em alguns minutos ou consulte à mão no link oficial."
        )
        return r

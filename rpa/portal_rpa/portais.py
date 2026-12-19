"""Registro de portais públicos mapeados.

Cada portal entra um a um, só com consulta pública oficial sem login.
O mapa completo (fluxo, campos, documentos, captcha) fica em
``docs/mapa-portais-juridicos.md`` na raiz do projeto.
"""

from __future__ import annotations

import os
from dataclasses import dataclass, field


@dataclass(frozen=True)
class Portal:
    id: str
    nome: str
    fonte: str
    url_consulta: str
    # Escopo pelo número CNJ: (justiça, tribunal). Vazio = qualquer.
    escopo: tuple[str, str] | None
    implementado: bool
    # Seletores CSS dos campos dos trechos do CNJ (chave = trecho).
    campos_trechos: dict[str, str] = field(default_factory=dict)
    # Campo único com o número formatado (alternativa aos trechos).
    campo_unico: str = ""
    botoes_pesquisa: tuple[str, ...] = ()
    observacao: str = ""


def _tjba_pje() -> Portal:
    # Mesma URL oficial do cliente Go; TJBA_CONSULTA_URL permite outro
    # host oficial do mesmo portal.
    url = os.environ.get(
        "TJBA_CONSULTA_URL",
        "https://consultapublicapje.tjba.jus.br/pje/ConsultaPublica/listView.seam",
    )
    campos = {
        trecho: f'input[name*="{trecho}" i]'
        for trecho in (
            "numeroSequencial",
            "digitoVerificador",
            "ano",
            "ramoJustica",
            "tribunal",
            "origem",
        )
    }
    # Chaves internas em minúsculo, iguais às de NumeroCNJ.trechos().
    campos = {k.lower(): v for k, v in campos.items()}
    return Portal(
        id="tjba-pje",
        nome="TJBA — PJe consulta pública (1º grau)",
        fonte="TJBA/PJe (consulta pública via RPA)",
        url_consulta=url,
        escopo=("8", "05"),
        implementado=True,
        campos_trechos=campos,
        campo_unico='input[name*="numeroProcesso" i]',
        botoes_pesquisa=(
            'input[type="submit"][name*="search" i]',
            'input[type="submit"][value*="Pesquisar" i]',
            'button[type="submit"]',
            'input[type="submit"]',
        ),
        observacao=(
            "Formulário JSF fPP:numeroProcesso:* com os trechos do CNJ. "
            "Se pedir captcha, o RPA para e devolve bloqueado_captcha."
        ),
    )


def _projudi_ba() -> Portal:
    return Portal(
        id="projudi-ba",
        nome="TJBA — Projudi",
        fonte="TJBA/Projudi (consulta pública via RPA)",
        url_consulta="https://projudi.tjba.jus.br/projudi/AcessoPublico",
        escopo=("8", "05"),
        implementado=False,
        observacao=(
            "Juizados Especiais. Consulta pública sem login, mas com "
            "captcha de imagem: adaptador futuro no modo assistido "
            "(humano digita o código). Sem documentos públicos."
        ),
    )


def _eproc_ba() -> Portal:
    return Portal(
        id="eproc-ba",
        nome="TJBA — eproc (piloto)",
        fonte="TJBA/eproc (consulta pública via RPA)",
        url_consulta=(
            "https://eproc1g.tjba.jus.br/eproc/"
            "externo_controlador.php?acao=processo_consulta_publica"
        ),
        escopo=("8", "05"),
        implementado=False,
        observacao=(
            "Piloto em poucas varas; consulta pública com captcha. "
            "Mapeado para quando expandir."
        ),
    )


def _mapeado(id_, nome, fonte, url, escopo, observacao) -> Portal:
    """Portal pesquisado e mapeado, ainda sem adaptador: a consulta
    devolve mensagem clara + link oficial, nunca tenta login/captcha."""
    return Portal(
        id=id_, nome=nome, fonte=fonte, url_consulta=url,
        escopo=escopo, implementado=False, observacao=observacao,
    )


def registro() -> dict[str, Portal]:
    portais = [
        _tjba_pje(),
        _projudi_ba(),
        _eproc_ba(),
        # Fontes diretas oficiais sem login/captcha (API/webservice):
        # adaptador programático é o próximo passo, ver mapa.
        _mapeado(
            "tjse-api", "TJSE — API de dados abertos",
            "TJSE (API pública de dados abertos)",
            "https://www.tjse.jus.br/portal/transparencia/dados-abertos",
            ("8", "25"),
            "API REST pública sem autenticação, limite oficial de "
            "10 chamadas/min/IP. Adaptador direto planejado; por "
            "enquanto a base nacional DataJud cobre Sergipe.",
        ),
        _mapeado(
            "tjam-webservice", "TJAM — webservice de dados abertos",
            "TJAM (webservice público)",
            "https://www.tjam.jus.br/index.php/dados-abertos",
            ("8", "04"),
            "Webservice público sem autenticação nem habilitação "
            "prévia (Projudi/SAJ). Adaptador direto planejado; por "
            "enquanto a base nacional DataJud cobre o Amazonas.",
        ),
        _mapeado(
            "tjgo-projudi", "TJGO — Projudi serviços públicos",
            "TJGO/Projudi (webservice público)",
            "https://projudi.tjgo.jus.br",
            ("8", "09"),
            "Webservice público; o tribunal recomenda acesso "
            "automatizado fora do expediente (19h–7h). Adaptador "
            "direto planejado respeitando esse horário.",
        ),
        # Portais web sem login, mas com captcha: só modo assistido
        # quando houver adaptador; hoje, link manual + DataJud.
        _mapeado(
            "projudi-pr", "TJPR — Projudi consulta pública",
            "TJPR/Projudi (consulta pública)",
            "https://projudi.tjpr.jus.br/projudi_consulta/",
            ("8", "16"),
            "Sem login, com reCAPTCHA: adaptador futuro no modo "
            "assistido (humano resolve a verificação).",
        ),
        _mapeado(
            "esaj-tjsp", "TJSP — e-SAJ consulta pública (1º grau)",
            "TJSP/e-SAJ (consulta pública)",
            "https://esaj.tjsp.jus.br/cpopg",
            ("8", "26"),
            "Sem login para andamento, captcha relatado a cada "
            "consulta: adaptador futuro no modo assistido.",
        ),
        _mapeado(
            "eproc-tjsc", "TJSC — eproc consulta pública (1º grau)",
            "TJSC/eproc (consulta pública)",
            "https://eprocwebcon.tjsc.jus.br/consulta1g/"
            "externo_controlador.php?acao=processo_consulta_publica",
            ("8", "24"),
            "Sem login, com verificação Cloudflare/Turnstile: "
            "adaptador eproc parametrizado futuro, modo assistido.",
        ),
    ]
    return {p.id: p for p in portais}

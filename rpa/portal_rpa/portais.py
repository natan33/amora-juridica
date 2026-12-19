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


def registro() -> dict[str, Portal]:
    portais = [_tjba_pje(), _projudi_ba(), _eproc_ba()]
    return {p.id: p for p in portais}

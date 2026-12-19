"""Extração pura de movimentações do HTML (sem navegador).

Mesma regra do cliente Go: só linhas de tabela com data/hora viram
movimentação (data/hora + nome). Capa, partes e advogados ficam de
fora porque não têm data na linha — e CPF que aparecer num nome é
ocultado. Documentos nunca são baixados nem linkados.
"""

from __future__ import annotations

import html as html_lib
import re

from .modelos import Movimentacao

_RE_LINHA = re.compile(r"<tr\b[^>]*>(.*?)</tr>", re.I | re.S)
_RE_CELULA = re.compile(r"<t[dh]\b[^>]*>(.*?)</t[dh]>", re.I | re.S)
_RE_TAGS = re.compile(r"<[^>]+>", re.S)
_RE_ESPACOS = re.compile(r"\s+")
_RE_CPF = re.compile(r"\b\d{3}\.\d{3}\.\d{3}-\d{2}\b|\b\d{11}\b")
_RE_DATAHORA = re.compile(
    r"(\d{2})/(\d{2})/(\d{4})(?:\s+(\d{2}):(\d{2})(?::(\d{2}))?)?"
)

_MARCADORES_NAO_ENCONTRADO = [
    "nenhum resultado encontrado",
    "nenhum processo encontrado",
    "nao foram encontrados processos",
    "erro ao consultar processos",
]


def texto_limpo(fragmento: str) -> str:
    sem_tags = _RE_TAGS.sub(" ", fragmento)
    return _RE_ESPACOS.sub(" ", html_lib.unescape(sem_tags)).strip()


def nao_encontrado(pagina: str) -> bool:
    import unicodedata

    texto = "".join(
        c
        for c in unicodedata.normalize("NFKD", texto_limpo(pagina).lower())
        if not unicodedata.combining(c)
    )
    return any(m in texto for m in _MARCADORES_NAO_ENCONTRADO)


def extrair_movimentacoes(pagina: str) -> list[Movimentacao]:
    vistas: set[str] = set()
    movimentacoes: list[Movimentacao] = []
    for linha in _RE_LINHA.findall(pagina):
        celulas = _RE_CELULA.findall(linha)
        if len(celulas) < 2:
            continue
        data_iso = ""
        nome = ""
        for celula in celulas:
            texto = texto_limpo(celula)
            if not data_iso:
                m = _RE_DATAHORA.search(texto)
                if m and len(texto) <= len(m.group(0)) + 2:
                    hora, minuto, segundo = m.group(4), m.group(5), m.group(6)
                    if not hora:
                        hora, minuto, segundo = "00", "00", "00"
                    if not segundo:
                        segundo = "00"
                    data_iso = (
                        f"{m.group(3)}-{m.group(2)}-{m.group(1)}"
                        f"T{hora}:{minuto}:{segundo}-03:00"
                    )
                    continue
            if not nome and texto and not _RE_DATAHORA.search(texto):
                nome = texto
        if not data_iso or not nome:
            continue
        nome = _RE_CPF.sub("[documento oculto]", nome)[:200]
        chave = f"{data_iso}|{nome}"
        if chave in vistas:
            continue
        vistas.add(chave)
        movimentacoes.append(Movimentacao(data_hora=data_iso, nome=nome))
    movimentacoes.sort(key=lambda m: m.data_hora)
    return movimentacoes


def link_detalhe(pagina: str) -> str:
    """Link do detalhe na lista de resultados (padrões do PJe)."""
    for href in re.findall(r"<a\b[^>]*href\s*=\s*\"([^\"]+)\"", pagina, re.I):
        href = html_lib.unescape(href)
        baixo = href.lower()
        if "idprocesso" in baixo or "detalhe" in baixo:
            return href
    return ""

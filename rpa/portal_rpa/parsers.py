"""Extração pura de movimentações do HTML (sem navegador).

Mesma regra do cliente Go: só linhas de tabela com data/hora viram
movimentação (data/hora + nome). Capa, partes e advogados ficam de
fora porque não têm data na linha — e CPF que aparecer num nome é
ocultado. Documentos nunca são baixados nem linkados.
"""

from __future__ import annotations

import html as html_lib
import re
from html.parser import HTMLParser

from .modelos import Movimentacao

_RE_LINHA = re.compile(r"<tr\b[^>]*>(.*?)</tr>", re.I | re.S)
_RE_CELULA = re.compile(r"<t[dh]\b[^>]*>(.*?)</t[dh]>", re.I | re.S)
_RE_TAGS = re.compile(r"<[^>]+>", re.S)
_RE_ESPACOS = re.compile(r"\s+")
_RE_CPF = re.compile(r"\b\d{3}[.\s]?\d{3}[.\s]?\d{3}[-\s]?\d{2}\b|\b\d{11}\b")
_RE_CNPJ = re.compile(r"\b\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}\b|\b\d{14}\b")
_RE_EMAIL = re.compile(r"[\w.+-]+@[\w-]+\.[\w.-]+")

# Tetos anti-DoS: página maior que isso não é consulta pública normal.
MAX_HTML = 2_000_000
MAX_LINHAS = 5_000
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


class _ColetorLinhas(HTMLParser):
    """Coleta linhas/células de tabela em tempo linear (sem regex
    sobre HTML aninhado, que era quadrático — red team nº 4)."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.linhas: list[list[str]] = []
        self._linha: list[str] | None = None
        self._celula: list[str] | None = None

    def handle_starttag(self, tag, attrs):
        if tag == "tr" and len(self.linhas) < MAX_LINHAS:
            self._linha = []
        elif tag in ("td", "th") and self._linha is not None:
            self._celula = []

    def handle_endtag(self, tag):
        if tag in ("td", "th") and self._celula is not None \
                and self._linha is not None:
            self._linha.append(_RE_ESPACOS.sub(
                " ", "".join(self._celula)).strip())
            self._celula = None
        elif tag == "tr" and self._linha is not None:
            self.linhas.append(self._linha)
            self._linha = None
            self._celula = None

    def handle_data(self, dados):
        if self._celula is not None:
            self._celula.append(dados)


def extrair_movimentacoes(pagina: str) -> list[Movimentacao]:
    if len(pagina) > MAX_HTML:
        pagina = pagina[:MAX_HTML]
    coletor = _ColetorLinhas()
    try:
        coletor.feed(pagina)
    except Exception:
        return []
    vistas: set[str] = set()
    movimentacoes: list[Movimentacao] = []
    for celulas in coletor.linhas:
        if len(celulas) < 2:
            continue
        data_iso = ""
        nome = ""
        for texto in celulas:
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
        nome = _RE_CNPJ.sub("[documento oculto]", nome)
        nome = _RE_CPF.sub("[documento oculto]", nome)
        nome = _RE_EMAIL.sub("[e-mail oculto]", nome)[:200]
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

"""Detecção de captcha/verificação para PARAR, nunca para passar.

Função pura sobre o HTML: testável sem navegador. Conservadora de
propósito — na dúvida, bloqueia e explica, igual ao cliente Go.
Widget invisível (ex.: reCAPTCHA v3, só script) sozinho não bloqueia:
procuramos sinais de desafio visível/interativo ou página de bloqueio.
"""

from __future__ import annotations

import re

# Sinais fortes: desafio interativo presente na página.
_SINAIS_FORTES = [
    r"class\s*=\s*[\"'][^\"']*g-recaptcha",
    r"iframe[^>]+src\s*=\s*[\"'][^\"']*recaptcha",
    r"class\s*=\s*[\"'][^\"']*h-captcha",
    r"iframe[^>]+src\s*=\s*[\"'][^\"']*hcaptcha\.com",
    r"class\s*=\s*[\"'][^\"']*cf-turnstile",
    r"iframe[^>]+src\s*=\s*[\"'][^\"']*challenges\.cloudflare\.com",
    r"iframe[^>]+src\s*=\s*[\"'][^\"']*arkoselabs\.com",
    r"<input[^>]+name\s*=\s*[\"'][^\"']*captcha",
    r"<img[^>]+alt\s*=\s*[\"'][^\"']*captcha",
    r"geetest",
]

# Textos de página de verificação/bloqueio (já sem acento na comparação).
_TEXTOS = [
    "nao sou um robo",
    "verificacao de seguranca",
    "confirme que voce e humano",
    "verify you are human",
    "checking your browser",
    "just a moment",
    "digite o codigo da imagem",
    "codigo de verificacao",
    "deslize para",
    "arraste para",
    "acesso negado",
]


def _sem_acento(texto: str) -> str:
    import unicodedata

    return "".join(
        c for c in unicodedata.normalize("NFKD", texto)
        if not unicodedata.combining(c)
    )


def detectar_captcha(html: str) -> str:
    """Devolve o motivo (sinal encontrado) ou "" se não há bloqueio."""
    if not html:
        return ""
    baixo = html.lower()
    for padrao in _SINAIS_FORTES:
        if re.search(padrao, baixo):
            return f"sinal de captcha na página ({padrao.split(chr(92))[0]}...)"
    texto = _sem_acento(baixo)
    for marcador in _TEXTOS:
        if marcador in texto:
            return f"texto de verificação na página: {marcador!r}"
    # "captcha" solto em id/class de elemento visível também bloqueia,
    # mas script/comentário citando a palavra, não.
    if re.search(r"<(div|span|input|img|iframe)[^>]+(id|class)\s*=\s*[\"'][^\"']*captcha", baixo):
        return "elemento de captcha na página"
    return ""

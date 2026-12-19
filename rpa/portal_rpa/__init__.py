"""RPA de consulta pública de processos do Portal de Processos.

Regras inegociáveis:
- Somente consulta pública, sem login, sem credenciais.
- Captcha/anti-bot/WAF nunca é contornado: detectou, para e devolve
  status ``bloqueado_captcha`` com link para consulta manual.
- Só movimentações (data/hora + nome). Partes, CPF e documentos
  nunca são extraídos.
"""

__version__ = "0.1.0"

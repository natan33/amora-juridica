"""Contrato JSON do RPA, compatível com o backend Go.

Os nomes de campo espelham o ``TJBAExposto``/``Resultado`` do Go
(``ok``, ``status``, ``url_consulta``, ``movimentacoes`` com
``data_hora``/``nome``) para o backend consumir sem tradução.
"""

from __future__ import annotations

from dataclasses import asdict, dataclass, field
from datetime import datetime, timezone

STATUS_OK = "ok"
STATUS_BLOQUEADO_CAPTCHA = "bloqueado_captcha"
STATUS_NAO_ENCONTRADO = "nao_encontrado"
STATUS_FORA_DE_ESCOPO = "fora_de_escopo"
STATUS_ERRO = "erro"


@dataclass
class Movimentacao:
    data_hora: str  # ISO 8601 com -03:00
    nome: str


@dataclass
class Resultado:
    ok: bool
    status: str
    fonte: str
    numero_formatado: str
    url_consulta: str  # link para consulta manual no portal oficial
    total_movimentacoes: int = 0
    ultima_movimentacao: Movimentacao | None = None
    movimentacoes: list[Movimentacao] = field(default_factory=list)
    avisos: list[str] = field(default_factory=list)
    erro: str = ""
    consultado_em: str = ""

    def finalizar(self) -> "Resultado":
        self.total_movimentacoes = len(self.movimentacoes)
        if self.movimentacoes:
            self.ultima_movimentacao = self.movimentacoes[-1]
        if not self.consultado_em:
            self.consultado_em = datetime.now(timezone.utc).isoformat()
        return self

    def para_json(self) -> dict:
        dados = asdict(self.finalizar())
        # Igual ao Go (omitempty): sem ruído quando vazio.
        if not dados["erro"]:
            dados.pop("erro")
        if not dados["avisos"]:
            dados.pop("avisos")
        if dados["ultima_movimentacao"] is None:
            dados.pop("ultima_movimentacao")
        return dados

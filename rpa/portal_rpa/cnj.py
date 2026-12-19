"""Validação do número CNJ (funções puras, sem rede)."""

from __future__ import annotations

import re
from dataclasses import dataclass


@dataclass(frozen=True)
class NumeroCNJ:
    digitos: str  # 20 dígitos, sem máscara

    @property
    def formatado(self) -> str:
        d = self.digitos
        return f"{d[:7]}-{d[7:9]}.{d[9:13]}.{d[13]}.{d[14:16]}.{d[16:]}"

    @property
    def sequencial(self) -> str:
        return self.digitos[:7]

    @property
    def digito_verificador(self) -> str:
        return self.digitos[7:9]

    @property
    def ano(self) -> str:
        return self.digitos[9:13]

    @property
    def justica(self) -> str:
        return self.digitos[13]

    @property
    def tribunal(self) -> str:
        return self.digitos[14:16]

    @property
    def origem(self) -> str:
        return self.digitos[16:20]

    def trechos(self) -> dict[str, str]:
        """Trechos pelo nome usado nos campos do PJe (fPP:numeroProcesso:*)."""
        return {
            "numerosequencial": self.sequencial,
            "digitoverificador": self.digito_verificador,
            "ano": self.ano,
            "ramojustica": self.justica,
            "tribunal": self.tribunal,
            "origem": self.origem,
        }

    def digito_valido(self) -> bool:
        # Módulo 97 dígito a dígito. Regra CNJ (Res. 65/2008):
        # DD = 98 - ((NNNNNNN AAAA J TR OOOO + "00") mod 97), ou seja,
        # os 18 dígitos sem o verificador seguidos de "00".
        base = self.digitos[:7] + self.digitos[9:] + "00"
        resto = 0
        for ch in base:
            resto = (resto * 10 + int(ch)) % 97
        return int(self.digito_verificador) == 98 - resto


def parse(texto: str) -> NumeroCNJ:
    digitos = re.sub(r"\D", "", texto or "")
    if len(digitos) != 20:
        raise ValueError(
            f"O número do processo tem 20 dígitos; recebi {len(digitos)}."
        )
    return NumeroCNJ(digitos)

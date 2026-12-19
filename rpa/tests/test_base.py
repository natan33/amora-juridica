from pathlib import Path

import pytest

from portal_rpa import captcha, cnj, parsers
from portal_rpa.modelos import Resultado

FIXTURES = Path(__file__).parent / "fixtures"


def fixture(nome: str) -> str:
    return (FIXTURES / nome).read_text(encoding="utf-8")


# --- CNJ ---


def test_cnj_parse_e_trechos():
    n = cnj.parse("1234567-04.2024.8.05.0001")
    assert n.formatado == "1234567-04.2024.8.05.0001"
    assert n.justica == "8" and n.tribunal == "05"
    assert n.trechos()["numerosequencial"] == "1234567"
    assert n.digito_valido()


def test_cnj_digito_invalido():
    assert not cnj.parse("1234567-05.2024.8.05.0001").digito_valido()


def test_cnj_curto_erro():
    with pytest.raises(ValueError):
        cnj.parse("123")


# --- Captcha: detectar para parar ---


def test_captcha_detectado():
    assert captcha.detectar_captcha(fixture("captcha.html"))


def test_captcha_ausente_nao_bloqueia():
    assert captcha.detectar_captcha(fixture("detalhe_tjba.html")) == ""


def test_recaptcha_v3_so_script_nao_bloqueia():
    html = '<script src="https://www.google.com/recaptcha/api.js?render=x"></script><p>Consulta</p>'
    assert captcha.detectar_captcha(html) == ""


# --- Parsers ---


def test_extrair_movimentacoes_sem_partes_e_sem_cpf():
    movs = parsers.extrair_movimentacoes(fixture("detalhe_tjba.html"))
    assert [m.nome for m in movs] == [
        "Distribuído por sorteio",
        "Conclusão para decisão",
        "Publicado intimação de [documento oculto]",
    ]
    assert movs[0].data_hora == "2025-01-10T09:30:00-03:00"
    assert movs[-1].data_hora == "2025-03-20T00:00:00-03:00"
    assert all("Fulano" not in m.nome for m in movs)


def test_nao_encontrado():
    assert parsers.nao_encontrado(fixture("nao_encontrado.html"))
    assert not parsers.nao_encontrado(fixture("detalhe_tjba.html"))


def test_link_detalhe():
    html = '<a href="/pje/ConsultaPublica/Detalhe/listView.seam?idProcesso=42">abrir</a>'
    assert "idProcesso=42" in parsers.link_detalhe(html)
    assert parsers.link_detalhe("<p>sem link</p>") == ""


# --- Contrato JSON ---


def test_resultado_json_compativel_go():
    r = Resultado(
        ok=True,
        status="ok",
        fonte="TJBA/PJe (consulta pública)",
        numero_formatado="1234567-04.2024.8.05.0001",
        url_consulta="https://exemplo.invalid/consulta",
        movimentacoes=parsers.extrair_movimentacoes(fixture("detalhe_tjba.html")),
    )
    dados = r.para_json()
    assert dados["ok"] is True
    assert dados["total_movimentacoes"] == 3
    assert dados["ultima_movimentacao"]["nome"].startswith("Publicado")
    assert dados["movimentacoes"][0] == {
        "data_hora": "2025-01-10T09:30:00-03:00",
        "nome": "Distribuído por sorteio",
    }
    assert "erro" not in dados

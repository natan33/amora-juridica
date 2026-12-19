"""Orquestração com navegador fake: sem Chrome, sem portal ao vivo."""

from pathlib import Path

from portal_rpa import servico

FIXTURES = Path(__file__).parent / "fixtures"
NUMERO_BA = "1234567-04.2024.8.05.0001"


def fixture(nome: str) -> str:
    return (FIXTURES / nome).read_text(encoding="utf-8")


class NavegadorFake:
    """Roteiro de páginas: abertura, resultado da pesquisa, detalhe."""

    def __init__(self, paginas: list[str], campos_ok: bool = True):
        self._paginas = paginas
        self._indice = 0
        self._campos_ok = campos_ok
        self.preenchidos: dict[str, str] = {}
        self.url = ""

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        pass

    def abrir(self, url: str) -> None:
        self.url = url
        if self._indice < len(self._paginas) - 1 and "Detalhe" in url:
            self._indice += 1

    def html(self) -> str:
        return self._paginas[min(self._indice, len(self._paginas) - 1)]

    def url_atual(self) -> str:
        return self.url

    def preencher(self, seletor: str, texto: str) -> bool:
        if not self._campos_ok:
            return False
        self.preenchidos[seletor] = texto
        return True

    def clicar(self, seletores) -> bool:
        if self._indice < len(self._paginas) - 1:
            self._indice += 1
        return True

    def fechar(self) -> None:
        pass


def fabrica(fake):
    return lambda: fake


def test_fluxo_ok_com_detalhe():
    lista = (
        '<html><body><a href="https://consultapublicapje.tjba.jus.br'
        '/pje/ConsultaPublica/Detalhe/listView.seam?idProcesso=42">'
        "abrir</a></body></html>"
    )
    fake = NavegadorFake(
        ["<html><body>formulário</body></html>", lista, fixture("detalhe_tjba.html")]
    )
    r = servico.consultar(NUMERO_BA, fabrica_navegador=fabrica(fake))
    assert r.status == "ok" and r.ok
    assert r.total_movimentacoes == 3
    assert len(fake.preenchidos) == 6  # seis trechos do CNJ


def test_captcha_na_abertura_para():
    fake = NavegadorFake([fixture("captcha.html")])
    r = servico.consultar(NUMERO_BA, fabrica_navegador=fabrica(fake))
    assert r.status == "bloqueado_captcha"
    assert not r.ok and "não tenta passar" in r.erro
    assert r.url_consulta.startswith("https://consultapublicapje.tjba.jus.br")


def test_captcha_apos_pesquisa_para():
    fake = NavegadorFake(
        ["<html><body>form</body></html>", fixture("captcha.html")]
    )
    r = servico.consultar(NUMERO_BA, fabrica_navegador=fabrica(fake))
    assert r.status == "bloqueado_captcha"


def test_nao_encontrado():
    fake = NavegadorFake(
        ["<html><body>form</body></html>", fixture("nao_encontrado.html")]
    )
    r = servico.consultar(NUMERO_BA, fabrica_navegador=fabrica(fake))
    assert r.status == "nao_encontrado"
    assert any("não quer dizer que ele não existe" in a for a in r.avisos)


def test_fora_de_escopo_sem_navegador():
    def fabrica_quebra():
        raise AssertionError("não deveria abrir navegador")

    r = servico.consultar(
        "0000832-35.2018.4.01.3202", fabrica_navegador=fabrica_quebra
    )
    assert r.status == "fora_de_escopo"


def test_digito_invalido_sem_navegador():
    r = servico.consultar("1234567-05.2024.8.05.0001")
    assert r.status == "erro"


def test_portal_desconhecido():
    r = servico.consultar(NUMERO_BA, portal_id="inexistente")
    assert r.status == "erro" and "desconhecido" in r.erro


def test_projudi_sem_adaptador():
    r = servico.consultar(NUMERO_BA, portal_id="projudi-ba")
    assert r.status == "fora_de_escopo"


def test_sem_campo_vira_erro_explicado():
    fake = NavegadorFake(["<html><body>mudou</body></html>"], campos_ok=False)
    r = servico.consultar(NUMERO_BA, fabrica_navegador=fabrica(fake))
    assert r.status == "erro" and "campo" in r.erro


def test_navegador_quebra_degrada():
    class Quebrado(NavegadorFake):
        def abrir(self, url):
            raise RuntimeError("chrome morreu")

    r = servico.consultar(
        NUMERO_BA, fabrica_navegador=fabrica(Quebrado(["<html></html>"]))
    )
    assert r.status == "erro" and "chrome" not in r.erro


def test_modo_assistido_humano_resolve_captcha():
    # Página 1: captcha; humano "resolve" e a página vira o formulário;
    # pesquisa leva ao detalhe com movimentações.
    fake = NavegadorFake(
        [fixture("captcha.html"), fixture("detalhe_tjba.html")]
    )
    chamadas = []

    def aguardar(motivo):
        chamadas.append(motivo)
        fake._indice = 1  # humano resolveu; portal liberou

    # clicar() no fake avança o índice; já estamos na última página,
    # então a pesquisa lê o detalhe direto.
    r = servico.consultar(
        NUMERO_BA, fabrica_navegador=fabrica(fake), aguardar_humano=aguardar
    )
    assert chamadas, "deveria pausar para o humano"
    assert r.status == "ok" and r.total_movimentacoes == 3


def test_modo_assistido_captcha_continua_bloqueia():
    fake = NavegadorFake([fixture("captcha.html")])
    r = servico.consultar(
        NUMERO_BA,
        fabrica_navegador=fabrica(fake),
        aguardar_humano=lambda motivo: None,  # humano não resolveu
    )
    assert r.status == "bloqueado_captcha"


def test_mensagens_simples_fora_de_escopo_e_digito():
    r = servico.consultar("0000832-35.2018.4.01.3202")
    assert r.status == "fora_de_escopo"
    assert "não quer dizer que o processo não existe" in r.erro
    assert "DataJud" in r.erro
    r = servico.consultar("1234567-05.2024.8.05.0001")
    assert "Não consultamos nenhum portal" in r.erro


def test_mensagem_nao_encontrado_explica_sigilo():
    fake = NavegadorFake(
        ["<html><body>form</body></html>", fixture("nao_encontrado.html")]
    )
    r = servico.consultar(NUMERO_BA, fabrica_navegador=fabrica(fake))
    texto = " ".join(r.avisos)
    assert "sigilo" in texto and "DataJud" in texto


def test_portais_mapeados_alem_da_bahia():
    from portal_rpa.portais import registro

    reg = registro()
    for pid in ("tjse-api", "tjam-webservice", "tjgo-projudi",
                "projudi-pr", "esaj-tjsp", "eproc-tjsc"):
        assert pid in reg and not reg[pid].implementado
    # Número de SP no portal de SP: mapeado, mensagem clara + link.
    r = servico.consultar("0000001-74.2026.8.26.0001", portal_id="esaj-tjsp")
    assert r.status == "fora_de_escopo"
    assert "link oficial" in r.erro and r.url_consulta.startswith("https://")
    # Número da Bahia no portal de SP: fora da região, explica.
    r = servico.consultar(NUMERO_BA, portal_id="esaj-tjsp")
    assert "não é da região" in r.erro


def test_preenchimento_parcial_nao_pesquisa():
    # Só 1 campo aceita preencher: não pode pesquisar outro processo.
    class Parcial(NavegadorFake):
        def preencher(self, seletor, texto):
            return "ano" in seletor

    fake = Parcial(["<html><body>form</body></html>",
                    fixture("detalhe_tjba.html")])
    r = servico.consultar(NUMERO_BA, fabrica_navegador=fabrica(fake))
    assert r.status == "erro" and not r.ok


def test_detalhe_de_outro_numero_nao_exibe():
    detalhe_outro = fixture("detalhe_tjba.html").replace(
        "1234567-04.2024.8.05.0001", "9999999-99.2024.8.05.0001")
    lista = ('<html><body><a href="https://consultapublicapje.tjba.jus.br'
             '/pje/ConsultaPublica/Detalhe/listView.seam?idProcesso=42">'
             "abrir</a></body></html>")
    fake = NavegadorFake(
        ["<html><body>formulário</body></html>", lista, detalhe_outro])
    r = servico.consultar(NUMERO_BA, fabrica_navegador=fabrica(fake))
    assert not r.ok and r.total_movimentacoes == 0


def test_parser_html_patologico_e_redacao():
    import time

    from portal_rpa import parsers

    pagina = "<tr><td>" * 20000
    inicio = time.monotonic()
    parsers.extrair_movimentacoes(pagina)
    assert time.monotonic() - inicio < 2
    html = ("<table><tr><td>10/01/2025</td>"
            "<td>Intimação 123 456 789 09 e fulano@exemplo.com</td>"
            "</tr></table>")
    movs = parsers.extrair_movimentacoes(html)
    assert movs and "123" not in movs[0].nome and "@" not in movs[0].nome

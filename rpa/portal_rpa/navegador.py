"""Borda com o navegador: SeleniumBase em modo regular.

Sem UC Mode, sem CDP Mode, sem solve_captcha, sem troca de
User-Agent: é um WebDriver comum que abre a página pública, espera
elementos, digita, clica e lê o HTML. Se surgir captcha, quem chama
para e registra ``bloqueado_captcha`` (ver servico.py).

O import do SeleniumBase é preguiçoso: testes unitários e a CLI
offline funcionam sem a dependência instalada.
"""

from __future__ import annotations

from typing import Protocol


class Navegador(Protocol):
    """O mínimo que o serviço usa — fakeável em teste sem Chrome."""

    def abrir(self, url: str) -> None: ...
    def html(self) -> str: ...
    def url_atual(self) -> str: ...
    def preencher(self, seletor: str, texto: str) -> bool: ...
    def clicar(self, seletores: tuple[str, ...]) -> bool: ...
    def fechar(self) -> None: ...


class NavegadorSeleniumBase:
    def __init__(self, headless: bool = True, timeout: int = 20):
        self._headless = headless
        self._timeout = timeout
        self._sb = None
        self._contexto = None

    def __enter__(self) -> "NavegadorSeleniumBase":
        from seleniumbase import SB  # import preguiçoso de propósito

        self._contexto = SB(
            headless=self._headless,
            locale="pt-BR",
            window_size="1366,768",
            chromium_arg="--disable-dev-shm-usage",
        )
        self._sb = self._contexto.__enter__()
        self._sb.set_default_timeout(self._timeout)
        return self

    def __exit__(self, *exc) -> None:
        self.fechar()

    def fechar(self) -> None:
        if self._contexto is not None:
            self._contexto.__exit__(None, None, None)
            self._contexto = None
            self._sb = None

    def abrir(self, url: str) -> None:
        self._sb.goto(url)

    def html(self) -> str:
        return self._sb.get_page_source() or ""

    def url_atual(self) -> str:
        return self._sb.get_current_url() or ""

    def preencher(self, seletor: str, texto: str) -> bool:
        if not self._sb.is_element_present(seletor):
            return False
        self._sb.type(seletor, texto)
        return True

    def clicar(self, seletores: tuple[str, ...]) -> bool:
        for seletor in seletores:
            if self._sb.is_element_present(seletor):
                self._sb.click(seletor, timeout=10)
                return True
        return False


def fabrica_padrao(headless: bool = True, timeout: int = 20):
    """Fábrica de navegador para o serviço (context manager)."""

    def criar() -> NavegadorSeleniumBase:
        return NavegadorSeleniumBase(headless=headless, timeout=timeout)

    return criar

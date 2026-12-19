"""Serviço HTTP mínimo (só biblioteca padrão) para o backend Go.

Rotas:
    GET /saude
    GET /consultar?numero=...&portal=tjba-pje

Pensado para rodar ao lado do Go (localhost/rede interna), nunca
exposto direto à internet: quem impõe rate limit por IP é o Go, e
aqui a trava de uma consulta por vez por portal já protege a fonte.
O número consultado não vai para o log.
"""

from __future__ import annotations

import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

from .servico import consultar


class _Manipulador(BaseHTTPRequestHandler):
    def log_message(self, formato, *args):  # sem query no log
        caminho = urlparse(self.path).path
        print(f"{self.command} {caminho}")

    def _json(self, status: int, corpo: dict) -> None:
        dados = json.dumps(corpo, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(dados)))
        self.end_headers()
        self.wfile.write(dados)

    def do_GET(self) -> None:
        url = urlparse(self.path)
        if url.path == "/saude":
            self._json(200, {"ok": True, "servico": "portal-rpa"})
            return
        if url.path == "/consultar":
            params = parse_qs(url.query)
            numero = (params.get("numero") or [""])[0]
            portal = (params.get("portal") or ["tjba-pje"])[0]
            if not numero:
                self._json(400, {"erro": "Informe ?numero=..."})
                return
            resultado = consultar(numero, portal_id=portal)
            self._json(200, resultado.para_json())
            return
        self._json(404, {"erro": "Rota não encontrada."})


def servir(host: str = "127.0.0.1", porta: int = 8090) -> None:
    servidor = ThreadingHTTPServer((host, porta), _Manipulador)
    print(f"portal-rpa ouvindo em http://{host}:{porta} (Ctrl+C para parar)")
    try:
        servidor.serve_forever()
    except KeyboardInterrupt:
        pass

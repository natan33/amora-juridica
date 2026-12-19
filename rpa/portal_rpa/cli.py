"""CLI do RPA.

Exemplos:
    portal-rpa portais
    portal-rpa consultar 1234567-04.2024.8.05.0001
    portal-rpa consultar 1234567-04.2024.8.05.0001 --portal tjba-pje --headed
    portal-rpa analisar-html pagina-salva.html
    portal-rpa servir --porta 8090

``consultar`` sempre imprime JSON (contrato em modelos.py).
Códigos de saída: 0 = ok; 2 = bloqueado_captcha/nao_encontrado/
fora_de_escopo; 1 = erro.
"""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from . import parsers
from .modelos import STATUS_OK
from .navegador import fabrica_padrao
from .portais import registro
from .servico import consultar


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        prog="portal-rpa",
        description="RPA de consulta pública de processos "
        "(sem login, sem burlar captcha).",
    )
    sub = parser.add_subparsers(dest="comando", required=True)

    sub.add_parser("portais", help="lista os portais mapeados")

    p_consultar = sub.add_parser("consultar", help="consulta um número CNJ")
    p_consultar.add_argument("numero")
    p_consultar.add_argument("--portal", default="tjba-pje")
    p_consultar.add_argument(
        "--headed", action="store_true", help="mostra o navegador (depuração)"
    )
    p_consultar.add_argument("--timeout", type=float, default=60.0)
    p_consultar.add_argument(
        "--assistido",
        action="store_true",
        help="navegador visível; se o portal pedir captcha, pausa "
        "para VOCÊ resolver na tela e continua depois",
    )

    p_html = sub.add_parser(
        "analisar-html", help="extrai movimentações de um HTML salvo (offline)"
    )
    p_html.add_argument("arquivo")

    p_servir = sub.add_parser(
        "servir", help="sobe o serviço HTTP que o backend Go consome"
    )
    p_servir.add_argument("--porta", type=int, default=8090)
    p_servir.add_argument("--host", default="127.0.0.1")

    args = parser.parse_args(argv)

    if args.comando == "portais":
        for portal in registro().values():
            estado = "implementado" if portal.implementado else "mapeado, sem adaptador"
            print(f"{portal.id:12} {portal.nome} [{estado}]")
            if portal.url_consulta:
                print(f"{'':12} {portal.url_consulta}")
            if portal.observacao:
                print(f"{'':12} {portal.observacao}")
        return 0

    if args.comando == "consultar":
        aguardar = None
        if args.assistido:
            def aguardar(motivo: str) -> None:
                print(
                    f"\nO portal pediu verificação ({motivo}). "
                    "Resolva na janela do navegador e aperte Enter aqui "
                    "para continuar...",
                    file=sys.stderr,
                )
                input()
        resultado = consultar(
            args.numero,
            portal_id=args.portal,
            fabrica_navegador=fabrica_padrao(
                headless=not (args.headed or args.assistido)
            ),
            timeout_total=args.timeout,
            aguardar_humano=aguardar,
        )
        print(json.dumps(resultado.para_json(), ensure_ascii=False, indent=2))
        if resultado.status == STATUS_OK:
            return 0
        return 1 if resultado.status == "erro" else 2

    if args.comando == "analisar-html":
        pagina = Path(args.arquivo).read_text(encoding="utf-8", errors="replace")
        movimentacoes = parsers.extrair_movimentacoes(pagina)
        print(
            json.dumps(
                {
                    "total_movimentacoes": len(movimentacoes),
                    "movimentacoes": [
                        {"data_hora": m.data_hora, "nome": m.nome}
                        for m in movimentacoes
                    ],
                },
                ensure_ascii=False,
                indent=2,
            )
        )
        return 0

    if args.comando == "servir":
        from .servidor import servir

        servir(host=args.host, porta=args.porta)
        return 0

    return 1


if __name__ == "__main__":
    sys.exit(main())

# RPA de consulta pública (Python + SeleniumBase)

Agente que abre o portal jurídico **público** num navegador de
verdade, digita o número do processo, clica em pesquisar e traz as
movimentações (data/hora + nome) em JSON. É a parte que economiza o
tempo de quem hoje entra de portal em portal conferindo andamento:
uma consulta só, resposta em segundos, sem abrir cinco sites.

## Regras (inegociáveis)

- **Só consulta pública, sem login.** Nada de credencial de advogado
  ou parte.
- **Captcha nunca é contornado.** SeleniumBase em modo regular (sem
  UC Mode, sem CDP Mode, sem `solve_captcha`). Se o portal pedir
  verificação, o RPA para, devolve `bloqueado_captcha` e o link para
  a pessoa consultar à mão. No **modo assistido** (`--assistido`,
  navegador visível), ele pausa para a própria pessoa resolver o
  captcha na tela e continua depois — todos os portais da Bahia têm
  captcha, então esse é o caminho realista para uso no escritório.
- **Só movimentações.** Partes, CPF e documentos nunca são
  extraídos. Documento só entraria se fosse público e sem login —
  hoje nenhum portal mapeado oferece isso, então não baixamos nada.
- **Uma consulta por vez por portal**, com timeout. Sem varredura
  em massa: é consulta sob demanda, igual à de uma pessoa.

## Como rodar

```bash
cd rpa
python3 -m venv .venv && .venv/bin/pip install -e ".[dev]"

.venv/bin/portal-rpa portais
.venv/bin/portal-rpa consultar 1234567-04.2024.8.05.0001
.venv/bin/portal-rpa consultar 1234567-04.2024.8.05.0001 --assistido  # você resolve o captcha
.venv/bin/portal-rpa analisar-html pagina-salva.html                # offline
.venv/bin/portal-rpa servir --porta 8090                           # p/ o backend Go
```

Precisa de Chrome/Chromium instalado (o SeleniumBase baixa o driver
sozinho). Com Docker: `docker compose --profile rpa up` na raiz do
projeto e `RPA_URL=http://rpa:8090` no serviço do portal.

## Contrato JSON

Igual ao que o backend Go já usa para o TJBA:

```json
{
  "ok": true,
  "status": "ok",
  "fonte": "TJBA/PJe (consulta pública via RPA)",
  "numero_formatado": "1234567-04.2024.8.05.0001",
  "url_consulta": "https://consultapublicapje.tjba.jus.br/...",
  "total_movimentacoes": 3,
  "ultima_movimentacao": {"data_hora": "2025-03-20T00:00:00-03:00", "nome": "..."},
  "movimentacoes": [{"data_hora": "...", "nome": "..."}],
  "avisos": ["..."],
  "consultado_em": "..."
}
```

Status possíveis: `ok`, `bloqueado_captcha`, `nao_encontrado`,
`fora_de_escopo`, `erro`. Código de saída da CLI: 0 ok, 2 bloqueio/
não encontrado/fora de escopo, 1 erro.

## Estrutura

```
portal_rpa/
  cnj.py        validação do número (puro)
  captcha.py    detecção para parar (puro)
  parsers.py    movimentações do HTML (puro, sem partes/CPF)
  modelos.py    contrato JSON
  portais.py    registro de portais mapeados
  navegador.py  borda SeleniumBase (import preguiçoso)
  servico.py    orquestração com trava por portal e timeout
  servidor.py   HTTP mínimo p/ o Go (só biblioteca padrão)
  cli.py        comandos acima
tests/          fakes e fixtures, sem navegador nem portal ao vivo
```

O mapa dos portais (fluxo, campos, captcha, documentos) fica em
[`../docs/mapa-portais-juridicos.md`](../docs/mapa-portais-juridicos.md).

## Testes

```bash
.venv/bin/python -m pytest
```

22 testes com navegador fake e HTML de exemplo. Teste com navegador
de verdade é manual (`--headed`) ou marcado `e2e`, fora do run
padrão — portal de tribunal muda e captcha não se testa no automático.

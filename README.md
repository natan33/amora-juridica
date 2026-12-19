# Portal de Processos

Portal gratuito para qualquer pessoa consultar o andamento de um
processo pelo número CNJ, em linguagem simples. Sem cadastro.

## Em palavras simples

A pessoa digita o número do processo (20 dígitos), toca em
**Consultar** e vê:

1. De qual tribunal é o processo e de que ano — isso sai do próprio
   número, sem internet.
2. O resumo: tipo de processo, assunto, onde está, quando começou.
3. A última movimentação e o andamento completo, do mais recente
   para o mais antigo, com tradução simples dos termos mais comuns
   (ex.: "Conclusão" = foi para o juiz decidir).
4. As publicações do processo no Diário de Justiça Eletrônico
   Nacional (DJEN/CNJ) — é de publicação que costuma sair prazo.
   Mostramos data, tipo, partes/advogados como no diário, o teor
   completo (documento/e-mail/telefone ocultos), botão copiar e
   link oficial. Publicação aqui não é confirmação de leitura:
   prazo se confere no diário oficial.
5. Para processos da Bahia, também tenta ler direto da consulta
   pública do TJBA/PJe e cruza as duas fontes.
6. Opcional: um agente RPA em Python (SeleniumBase) abre o portal
   público do tribunal num navegador, pesquisa o número e traz as
   movimentações — o trabalho repetitivo de entrar de portal em
   portal, feito em segundos. Sem login e sem burlar captcha:
   se o portal pedir verificação, ele para e indica a consulta
   manual. Detalhes em [`rpa/README.md`](rpa/README.md).

7. **Ficha completa** com tudo que identifica o processo (vara,
   classe, assunto, partes, advogados, última movimentação e
   publicação), cada campo com a origem; campo sem fonte aparece
   como "não informado", nunca inventado.
8. **Planilha do escritório**: importa a base em Excel/CSV (pasta,
   cliente, vara, comarca, responsável…) **sem sair do navegador**,
   consulta a fila um por vez, marca divergências planilha × fonte
   pública e exporta o resultado em Excel/CSV. Detalhes em
   [`docs/ficha-completa.md`](docs/ficha-completa.md).

Se a base nacional estiver fora do ar ou lenta, o portal explica o
número mesmo assim e avisa com clareza — nunca mostra tela em branco
nem inventa resultado.

## Como rodar

### Com Docker (recomendado)

```bash
docker compose up --build
# abre em http://localhost:8080
```

Uma imagem só: o backend Go serve a API e o site. Sem banco e sem
Redis no MVP (cache de 5 min e limite de consultas ficam em memória;
só fazem falta com mais de uma instância).

### Sem Docker (desenvolvimento)

```bash
# terminal 1 — backend Go (porta 8080)
cd backend && go run ./cmd/portal

# terminal 2 — frontend React (porta 5173, com proxy para a API)
cd web && npm install && npm run dev
```

## API

| Rota | O que faz |
|---|---|
| `GET /api/saude` | Saúde do serviço |
| `GET /api/validar?numero=...` | Valida e explica o número, offline |
| `GET /api/processo?numero=...` | Explicação + DataJud + publicações DJEN (+ TJBA/RPA se Bahia) |
| `GET /api/prazo?data=AAAA-MM-DD&dias=5` | Estimativa de vencimento em dias úteis (CPC) |

Variáveis: veja `.env.example` (`DATAJUD_API_KEY` opcional,
`ALLOWED_ORIGINS` para front em outro domínio, `PORT`, `STATIC_DIR`,
`RPA_URL` para ligar o agente RPA).
Front separado: build com `VITE_API_URL=https://sua-api`.

## Testes

```bash
cd backend && go vet ./... && go test ./...
cd web && npm test && npm run build
cd rpa && python -m pytest
```

Só números públicos de exemplo/fictícios nos testes. Nenhum dado real
de cliente.

## Arquitetura

```
backend/   Go, só biblioteca padrão
  cmd/portal/          servidor HTTP
  internal/api/        rotas, rate limit, CORS, arquivos estáticos
  internal/cnj/        validação/explicação do número (offline)
  internal/datajud/    cliente da API pública do CNJ
  internal/tjba/       consulta pública TJBA/PJe (sem login)
  internal/cruzamento/ comparação DataJud x portal do tribunal
web/       React + TypeScript + Vite
rpa/       Python + SeleniumBase: consulta pública em navegador
           (opcional; o Go chama via RPA_URL e degrada sem ele)
docs/      decisões, mapa de portais, ferramentas p/ economizar horas
```

Os pacotes `cnj`, `datajud`, `tjba` e `cruzamento` foram
reaproveitados do projeto irmão **odisseu-jud-go** (mesmo autor),
com os testes. O portal adiciona a camada HTTP e a interface.

## Regras e limitações honestas

- **Só dados públicos.** Não exibimos CPF, documentos nem partes.
- **Captcha/WAF nunca é contornado.** Se o portal do tribunal pedir
  verificação anti-robô, o site avisa e indica a consulta manual.
- **A base nacional (DataJud) pode atrasar** em relação ao site do
  tribunal — às vezes meses. O aviso aparece na tela.
- Zero resultados **não prova** que o processo não existe (sigilo,
  carga pendente, atraso da base).
- **Não é aconselhamento jurídico.** A tradução dos andamentos é
  explicação geral dos termos.
- A consulta ao vivo depende da rede: em ambiente sem acesso bom ao
  DataJud/TJBA, o portal degrada para a explicação offline com aviso
  claro. A validação/explicação do número funciona sempre.
- Limite de 30 consultas/minuto por IP para proteger as fontes
  públicas.

## Publicação (quando o dono decidir)

Opções gratuitas comparadas em
[`docs/hospedagem-gratuita.md`](docs/hospedagem-gratuita.md).
Resumo: front no Cloudflare Pages; back no Oracle Always Free
(São Paulo) ou, sem cartão, no Render Free. Nada foi publicado ainda.

Mapa das fontes de publicação (DJEN, DOU, DOE, Querido Diário): [`docs/diarios-oficiais.md`](docs/diarios-oficiais.md). Desligar o DJEN: `DJEN_DESLIGADO=1`.

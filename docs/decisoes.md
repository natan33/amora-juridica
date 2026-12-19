# Decisões do MVP (pesquisador + analista, 19/12/2026)

## Usar

- **Go com `net/http` da biblioteca padrão** — 3 rotas não justificam
  framework (chi/gin/echo descartados: dependência e superfície a mais
  sem ganho). Roteamento por método do Go 1.22+ resolve.
- **React + TypeScript + Vite, CSS próprio** — sem biblioteca de UI:
  a tela é uma busca e um resultado; CSS próprio garante fonte grande,
  alvo de toque ≥ 52px e contraste sem brigar com tema de terceiros.
- **Cache e rate limit em memória** — uma instância no MVP.
  **Redis/PostgreSQL descartados por enquanto**: sem histórico de
  consultas e sem múltiplas instâncias, seriam infra sem uso. Entram
  quando houver escala ou contas/favoritos.
- **Validação do CNJ no cliente e no servidor** — máscara ao digitar
  evita consulta inútil; servidor confere de novo (nunca confiar só
  no front).
- **Reaproveitar odisseu-jud-go** (cnj/datajud/tjba/cruzamento) em vez
  de reescrever consulta — já testado, com captcha bloqueando sem bypass.
- **Imagem Docker única** (Go serve API + site) para rodar local e no
  plano B; front também pode ir separado (Cloudflare Pages) com
  `VITE_API_URL` + `ALLOWED_ORIGINS`.

## Descartar (e por quê)

- Framework Go, ORM, fila, microsserviços: complexidade sem uso no MVP.
- Login/cadastro: consulta pública não precisa; menos dado pessoal, melhor.
- Guardar histórico de consultas: privacidade — o número nem vai ao log.
- Scraping de tribunal com captcha: proibido pelas regras do projeto;
  só DataJud (API pública oficial) e consulta pública sem login.
- Exibir partes/advogados: fora do escopo e risco de dado sensível;
  foco em andamento.

## Critérios de UX (rigor tipo HIG, adaptado a leigo)

Uma tarefa por tela; rótulo sempre visível (nunca só placeholder);
exemplo do formato; contador de dígitos; botão principal grande e
único; erro em linguagem simples dizendo como corrigir; resultado
com última movimentação em destaque; fonte e atraso declarados;
imprimir/salvar; funciona no celular com uma mão.


## RPA SeleniumBase (19/12/2026, pedido do Natã)

- **Por quê:** economizar horas de advogado/equipe jurídica. Hoje
  conferir andamento é entrar em cada portal, digitar o número,
  esperar, ler. O RPA faz esse caminho repetitivo em segundos e
  devolve só as movimentações, na mesma tela da consulta. Não
  inventamos métrica de horas: o ganho real se mede usando.
- **SeleniumBase em modo regular** (`SB(headless=True)`), versão
  fixada. UC Mode/CDP Mode/`solve_captcha` ficam fora: são para
  evadir detecção anti-bot, e a regra do projeto é parar no
  captcha e devolver o link manual.
- **Serviço separado e opcional:** Python ao lado do Go, chamado
  via `RPA_URL` com timeout; sem ele (ou se ele cair), o portal
  segue com DataJud + TJBA HTTP. Uma consulta por vez por portal.
- **Parsing puro, navegador na borda:** captcha/movimentações são
  funções sobre HTML, testadas com fixtures e navegador fake.
  Portal novo entra um a um, só com consulta pública oficial
  mapeada em `docs/mapa-portais-juridicos.md`.
- **Documentos:** só se forem públicos e sem login. Nos portais
  mapeados até aqui isso não existe de forma pública, então o RPA
  não baixa documento nenhum.

## Publicações do DJEN (19/12/2026, pedido do Natã)

- **Por quê:** pensando como advogado, publicação/intimação é onde
  nasce prazo e onde se perde hora entrando em diário por diário.
  O DJEN é a fonte oficial nacional, com API pública sem login.
- **Fatia segura:** consulta só por número CNJ exato, em paralelo,
  cache de 1h, timeout de 10s, teto de 50 publicações, degradação
  graciosa (403/fora do ar vira aviso, portal segue).
- **Privacidade:** trecho redigido (CPF/CNPJ/e-mail/telefone),
  link só https `.jus.br`, lista de partes/OAB **não** exibida —
  decisão do Natã pendente (ver `docs/diarios-oficiais.md`).
- **Nunca** confirmar leitura/intimação nem automatizar Domicílio
  Judicial/Jus.br (login gov.br ouro, efeito jurídico).
- DOU/DOE/Querido Diário mapeados sem integração: sem API pública
  de consulta por CNJ ou fora do tema processual.

## Ficha completa e planilha do escritório (19/12/2026, pedido do Natã)

- Escritório trabalha com base em Excel e lê a publicação inteira:
  o portal mostra "tudo" (pasta, cliente, vara/turma, comarca,
  qualificação, responsável, advogados, partes) juntando planilha
  local + DataJud + DJEN, com origem por campo e "não informado"
  explícito. Partes/OAB aparecem como na publicação pública;
  CPF/CNPJ/e-mail/telefone sempre redigidos/mascarados na tela.
- Planilha nunca sai do navegador (importação/exportação locais,
  libs read/write-excel-file em chunk separado); só o número vai à
  consulta, no ritmo do rate limit. Divergência é marcada, nunca
  corrigida em silêncio.

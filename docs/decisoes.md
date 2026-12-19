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

# Segurança — red team local e correções (19/12/2026)

Red team autorizado **só neste sistema local** (Go + React + RPA
Python): nenhum portal externo foi atacado, nenhum captcha foi
contornado. Sondagens com payloads inofensivos e navegador fake.
Depois, o defensor corrigiu os achados reais com testes de
regressão. Este arquivo registra os dois lados.

## Achados do atacante (resumo, por severidade)

### Alta
1. **Sigilo/outro processo vazava pela `comparacao`** (só Bahia):
   o cruzamento DataJud×TJBA usava o primeiro hit sem conferir
   número exato nem `nivelSigilo`, expondo última movimentação no
   JSON mesmo com a capa suprimida.
2. **Um IP derrubava `/api/processo` para todos**: o limite global
   (60/min) era consumido antes do limite por IP (10/min); 60
   requisições inválidas de um IP geravam 429 para quem nunca
   consultou.
3. **Servidor RPA sem autenticação/rate limit/timeout de socket**
   (condicional: porta não é publicada no compose, mas se fosse,
   qualquer um dirigiria o navegador). Erros internos e entrada
   refletidos crus; headers de segurança ausentes.
4. **Parser de movimentações do RPA quadrático**: HTML crafted de
   72 KB levava ~3,6 s; página grande travaria CPU e a trava do
   portal.

### Média
5. **Preenchimento parcial aceito no RPA**: 1 de 6 trechos bastava
   para pesquisar; detalhe não conferido contra o número pedido —
   andamento de terceiro podia voltar como `ok`.
6. **Texto livre das fontes sem redação**: CPF espaçado, CNPJ e
   e-mail passavam; `sigiloso()` era fail-open para tipo inesperado.
7. **Contrato RPA confiado sem validação** no Go/front: lista sem
   teto, `url_consulta` arbitrária virando link "oficial".
8. **Amplificação**: 1 consulta Bahia = DataJud + TJBA + navegador,
   sem cache TJBA/RPA nem semáforo de concorrência.
9. **Timeouts desencontrados**: Go desiste em ~20–25 s, RPA podia
   segurar navegador/trava por minutos.
10. **`TRUST_PROXY=1` forjável**: X-Forwarded-For sem validar IP.
11. **Supply chain**: Go 1.23/Alpine 3.20 envelhecidos, sem
    `.dockerignore`, transitivas Python sem lock, `__pycache__`
    versionado, CI sem auditoria de dependências.

### Baixa
12. Parâmetros: lixo ao redor dos 20 dígitos aceito, `feriados`
    sem teto e refletido em erro.
13. Estáticos seguem symlink e servem dotfiles se caírem no
    `dist`; log do RPA com path cru.
14. CSP sem `base-uri`/`form-action`/`frame-ancestors`; front
    separado sem `_headers`; número em query string (log de proxy);
    input sem `maxLength`.
15. Cache DataJud retém número/payload por 1 h, sem teto de bytes;
    sem chave na env, toda consulta busca a wiki.

### Já estava bem defendido
Sem SQL/shell/`dangerouslySetInnerHTML`; React escapa texto;
`portal`/`alias` não vêm do usuário; captcha para e devolve link
manual (sem UC/CDP/`solve_captcha`); TJBA Go confina redirect/
form/detalhe ao mesmo host; tetos de corpo; headers + CSP; CORS
exato sem credenciais; log do Go sem query (número não vaza);
dígito verificador antes de chamar fonte; nenhum segredo no repo;
Docker non-root; CI com permissão mínima; Go sem dependências.

## Correções do defensor

- **Nº 1**: filtro de número exato + sigilo roda **antes** do
  cruzamento; `comparacao` só recebe processo já filtrado. Testes
  Bahia sigiloso e outro número conferindo a resposta inteira.
- **Nº 2**: limite por IP é checado **antes** do global; um IP só
  consome no máximo sua cota do global. Teste de regressão.
- **Nº 3**: servidor RPA com headers de segurança, `Server` sem
  versão, timeout de socket, teto de consultas simultâneas,
  timeout total alinhado ao Go (18 s), erro genérico para fora,
  entrada não refletida, log só com rota conhecida e **token
  compartilhado opcional** (`RPA_TOKEN`, header `X-RPA-Token` nos
  dois lados). Porta continua não publicada no compose.
- **Nº 4**: parser com teto de tamanho de HTML e de linhas;
  teste com HTML patológico.
- **Nº 5**: RPA exige os 6 trechos ou o campo único; sem botão
  submit genérico; página final precisa conter o número pedido,
  senão não extrai movimentação.
- **Nº 6**: redação defensiva na saída do Go e do RPA (CPF em
  qualquer separação, CNPJ, e-mail) em todas as fontes;
  `sigiloso()` fail-closed para tipo inesperado.
- **Nº 7**: Go valida o contrato RPA — status em allowlist, teto
  de 200 movimentações, nome truncado/redigido, número conferido,
  `url_consulta` só https em host `.jus.br` (senão some).
- **Nº 8 (parcial)**: semáforo de consultas em voo no backend.
  Cache TJBA/RPA e singleflight ficam como melhoria futura.
- **Nº 9**: timeout do RPA no servidor alinhado (18 s < Go 20 s).
- **Nº 10**: X-Forwarded-For só vale se for IP válido; IPv6
  normalizado por /64.
- **Nº 11 (parcial)**: `.dockerignore`, `.gitignore` completo e
  `__pycache__` fora do repo. Subir Go/Alpine, pin por digest,
  lock Python e auditoria no CI ficam para antes de publicar
  (exigem testar build/imagem, sem Docker neste ambiente).
- **Nº 12**: teto de tamanho do `numero`, teto de 100 feriados,
  erro sem refletir entrada.
- **Nº 13**: estático bloqueia dotfiles e confina symlink ao
  diretório do build; log do RPA sanitizado.
- **Nº 14 (parcial)**: CSP com `base-uri`/`form-action`/
  `frame-ancestors`; `maxLength` no input. `_headers` do front
  separado e número fora da query ficam para a publicação.

## Riscos aceitos / limitações honestas

- Nº 8 (cache/singleflight), nº 11 (versões de imagem/lock/CI) e
  nº 14 (`_headers`, query string) parciais, acima.
- Nº 15: cache DataJud em memória por 1 h é desenho do MVP
  (número não vai a log nem disco); teto de bytes fica futuro.
- Variáveis de ambiente (`TJBA_CONSULTA_URL`, `RPA_URL`) são
  fronteira do operador; quem controla env controla o servidor.
- Captcha invisível (reCAPTCHA v3 só script) não bloqueia por
  desenho: decisão registrada, risco de termos do portal.
- Consulta ao vivo continua sem validação neste ambiente (sem
  Chrome/Docker/rede brasileira): validar antes de publicar.

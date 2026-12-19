# Mapa de portais jurídicos públicos (19/12/2026)

Pesquisa na web pública, sem login e sem contornar captcha/WAF.
Regra do projeto: só consulta pública oficial; captcha = parar
(ou pausar para o humano no modo assistido); documento só se
público e sem login.

## Achado principal

**Nenhum portal da Bahia permite consulta pública 100% automática
sem humano**: PJe tem reCAPTCHA ("Não sou um robô"), Projudi BA tem
captcha de imagem e o eproc piloto também tem captcha. Por isso o
RPA tem dois modos: automático até onde o portal deixar (para com
`bloqueado_captcha`) e **assistido** (abre, preenche, pausa para a
pessoa resolver o captcha, extrai as movimentações). O DataJud
segue como a única fonte programática limpa — mas pode atrasar.

## Bahia

### TJBA — PJe consulta pública (1º grau) ✅ adaptador RPA
- URL oficial: https://consultapublicapje.tjba.jus.br/pje/ConsultaPublica/listView.seam
- Login: não (processo público). Captcha: **sim**, reCAPTCHA por busca.
- Campos: número do processo (trechos do CNJ, formulário JSF
  `fPP:numeroProcesso:*`), nome da parte, advogado, classe, CPF/CNPJ, OAB.
  **Nós só buscamos por número** — busca por CPF/nome fica fora.
- Movimentações: sim, tabela Movimento | Documento no detalhe,
  mais recente primeiro.
- Documentos sem login: **parcial** — documentos gerados pelo
  Judiciário (decisão/sentença) aparecem linkados; documentos das
  partes só com token/login. Sigilo nível 1: sem movimentação;
  níveis 2–5: nem aparece. **O RPA não baixa documento** nesta fase.
- Riscos: WAF por rede de origem (já vimos EOF deste ambiente),
  sessão efêmera do detalhe, 1 captcha por consulta.

### TJBA — Projudi (Juizados Especiais) 🗺️ mapeado
- URL oficial: https://projudi.tjba.jus.br/projudi/AcessoPublico
- Login: não. Captcha: **sim, de imagem** (campo Validação + Código).
- Campos: número do processo + código do captcha.
- Movimentações: sim, andamento de processo não sigiloso.
- Documentos sem login: **não** (só partes/advogados habilitados;
  código de acesso da carta de citação é credencial do caso, não usamos).
- Próximo adaptador BA, no modo assistido: cobre os Juizados, que
  o PJe não cobre.

### TJBA — eproc (piloto) 🗺️ mapeado
- URL: https://eproc1g.tjba.jus.br/eproc/externo_controlador.php?acao=processo_consulta_publica
- Piloto em poucas varas (desde 11/11/2025), substituindo o PJe aos
  poucos. Consulta pública com captcha. Se expandir, vira adaptador
  principal.

### Legado
- e-SAJ/SAJ do TJBA: tramitação vedada desde 31/03/2023 e link de
  consulta falhando. Tratar como morto, não integrar.

## Outros tribunais (mapa rápido)

| Portal | URL oficial | Login | Captcha | Movimentações | Documentos |
|---|---|---|---|---|---|
| e-SAJ TJSP | https://esaj.tjsp.jus.br/cpopg (1º grau) | não | sim (relatado) | sim | senha/login |
| Projudi TJPR | https://projudi.tjpr.jus.br/projudi_consulta/ | não | reCAPTCHA | sim | não |
| Projudi TJGO | https://projudi.tjgo.jus.br | a confirmar | a confirmar | sim | — |

**Projudi TJGO é a exceção interessante**: a transparência do TJGO
documenta webservice público de consulta e recomenda acesso
automatizado fora do expediente (19h–7h). É o único caso em que o
tribunal prevê automação — candidato a adaptador programático
legítimo, validando os termos antes.

## Fontes oficiais complementares

- **DataJud/CNJ**: API pública, capa + movimentações, sem partes.
  Limite de 120 req/min e uso não comercial sem autorização do CNJ.
  Atraso varia por tribunal — sempre avisar na tela.
- **DJEN/Comunica PJe**: publicações com texto, partes e OAB.
  Leitura pública; nunca confirmar leitura de intimação (efeito
  jurídico). Bloqueia IP fora do Brasil.

## Não verificado nesta rodada

- Host SPA `pje1g-consulta.tjba.jus.br` (sem fonte pública indexada;
  só o conhecimento prévio do projeto sustenta).
- URL exata da consulta pública PJe 2º grau do TJBA.
- Campos da consulta avançada do Projudi BA.
- EOF/WAF do consultapublicapje por rede externa (não reproduzível
  por leitura de texto; premissa do projeto mantida).

## Pesquisa nacional (19/12/2026, segunda rodada)

Além da Bahia: quais tribunais/portais têm consulta pública gratuita
sem login e, idealmente, sem captcha. Captcha/login só é afirmado
com evidência; o resto é **não confirmado**. Fontes secundárias
recentes (juscraper, guias de consulta) são marcadas como tal.

### Achado principal

A espinha dorsal nacional já existe e é o **DataJud/CNJ** (91
tribunais, API pública sem captcha; STF fora; chave pública vigente
na wiki, rotacionável; limite de 120 req/min e uso comercial só com
autorização do CNJ). Fora ele, só **três tribunais têm API/webservice
público oficial sem autenticação declarada**: TJAM, TJSE e TJGO.
Todo o resto é consulta web sem login, mas com captcha confirmado
ou provável — ou seja, só **modo assistido** (humano resolve a
verificação). Jus.br/PDPJ exige gov.br ouro: fora do escopo.

### Fontes diretas sem login e sem captcha (adaptador programático)

| Fonte | URL oficial | Limite/observação |
|---|---|---|
| DataJud/CNJ (nacional) | https://datajud-wiki.cnj.jus.br/api-publica | Já é a base do portal; capa + movimentações, sem partes; pode atrasar |
| DJEN/Comunica PJe | https://comunicaapi.pje.jus.br/api/v1/comunicacao | Publicações por número do processo; nunca confirmar leitura de intimação; bloqueia IP fora do Brasil (relato) |
| TJSE API dados abertos | https://www.tjse.jus.br/portal/transparencia/dados-abertos | Sem autenticação; **10 chamadas/min/IP** oficiais |
| TJAM webservice dados abertos | https://www.tjam.jus.br/index.php/dados-abertos | "Sem autenticação, sem habilitação prévia" (Projudi/SAJ) |
| TJGO Projudi ServicosPublicos | https://projudi.tjgo.jus.br | Automação prevista pelo tribunal **fora do expediente (19h–7h)** |

TJSE/TJAM/TJGO entraram no registro do RPA como mapeados
(`tjse-api`, `tjam-webservice`, `tjgo-projudi`): hoje a consulta
devolve mensagem clara + link oficial e o DataJud cobre esses
estados; o adaptador direto é o próximo passo, testando o schema
real da resposta antes de prometer.

### Candidatos a testar (1 chamada, sem credencial)

- MNI TJPE (`pjemni.app.tjpe.jus.br/1g/...?wsdl`) e ConsultaPJe
  TJPI (`pje.tjpi.jus.br/1g/ConsultaPJe?wsdl`): páginas oficiais
  sugerem público, mas MNI normalmente exige credencial — incerto.
- STF/STJ: busca por número único/origem sem login; captcha **não
  confirmado** (detalhes indexados por buscadores).
- Nova consulta pública PJe do TRF1/TJDFT (nov/2026) e resumo do
  TJRS por `numeroProcesso`: captcha não confirmado.

### Só modo assistido (sem login, com captcha)

- **PJe clássico** (`.../ConsultaPublica/listView.seam`): TRF3/5/6,
  TJMG/TJPE/TJCE/TJDFT/TJMA/TJRN/TJRO, TSE/TREs. Um adaptador
  parametrizado reaproveitando o do TJBA cobre vários.
- **eproc** (`externo_controlador.php?acao=processo_consulta_publica`):
  TJSC (Turnstile, fonte secundária), TJMG, TJSP, TJPR, TJMS, TRF2/
  TRF4 (Turnstile). Sistema que mais cresce nas migrações 2025–26.
  `eproc-tjsc` mapeado no registro.
- **TRTs** (`pje.trt<N>.jus.br/consultaprocessual`) e TST: código de
  confirmação relatado oficialmente (TRT15). Roteamento pelo trecho
  TR do número; automático via DataJud `api_publica_trt<N>`.
- **e-SAJ** TJAC/TJAL/TJCE/TJMS e TJSP (`esaj-tjsp` mapeado): captcha
  na busca segundo fonte secundária; acervo migrando para eproc.
- **Projudi web** TJPR (`projudi-pr` mapeado, reCAPTCHA) e TJRR
  (verificação de segurança, fonte secundária).
- TJMT nova consulta: "Não sou um robô" (fonte oficial).

### Não confirmado / não construir sobre boato

- Suposto JSON sem captcha do TJRJ (só fonte secundária, endpoint
  não localizado).
- Captcha de STF/STJ/TST, nova consulta TRF1/TJDFT, eproc
  TJRS/TJMG/TJSP e PJe tribunal a tribunal.
- Se MNI TJPE/TJPI dispensa credencial; schema real TJAM/TJSE.
- Enquadramento do portal gratuito no termo de uso do DataJud
  (não comercial × gratuito) — conferir antes de publicar.

### Fontes desta rodada

DataJud wiki e CNJ; DJEN (CNJ/CSJT); dados abertos TJAM, TJSE
(+ doc Postman oficial), TJGO transparência, TJPE/TJPI
transparência; STF/STJ/TST/TSE páginas oficiais de consulta; TRF1,
TRF3, TRF4, TRF6; eproc TJMG/TJSC/TJRS/TJSP/TJMS; e-SAJ TJCE;
TRT15 dúvidas frequentes; TJMT notícias; CNJ sobre Jus.br ouro.
Evidência secundária de captcha (dez/2026): juscraper
(github.com/jtrecenti/juscraper) e guias TrackJud/Custodio/
BaixarProcesso — usados só como relato, nunca como fonte oficial.

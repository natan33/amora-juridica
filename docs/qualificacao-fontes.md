# Qualificação de processo — fontes GitHub e oficiais

Pesquisa do Agente 2 (GitHub), 19/12/2026. Só entrou o que foi visto na página
do repositório/fonte (licença lida no README/metadados do GitHub). Sem commit/push.

## Conclusão curta

**Não achei, no GitHub, um projeto pronto que mapeie classe TPU → papel
processual** (autor/réu, exequente/executado, reclamante/reclamado,
impetrante/impetrado etc.) reaproveitável direto. O que existe e serve:

1. **A fonte da qualificação é o DJEN**, não o DataJud: a comunicação traz
   `destinatarios[]` com `nome` + `polo` (`"A"` = polo ativo, `"P"` = polo
   passivo) e `destinatarioadvogados[]` com nome/OAB/UF. O rótulo fino
   (autor × exequente × reclamante) precisa ser **derivado pela Amora** a
   partir de classe TPU + ramo/grau — tabela própria, pequena e auditável,
   com fallback "polo ativo/passivo" quando ambíguo (nunca chutar).
2. **TPU oficial vem do CNJ/SGT** (Excel, SQL e API de consulta pública),
   não de dataset de terceiro com licença não-comercial.
3. **Vocabulário de papéis**: a tabela oficial de tipos de parte do PJe
   (manual CSJT) lista os papéis e flags de polo — serve de dicionário,
   mas tem lacunas (vários papéis sem flag de polo preenchida).
4. Código aberto útil é de **cliente/parser DJEN+DataJud** (MIT) e de
   **skills jurídicas** (Apache-2.0/MIT) para checklist de qualificação —
   reaproveitar padrão/estrutura, reimplementando em Go/React.

Limitações que afetam a qualificação (vistas nas fontes):

- DataJud público **não traz nomes de partes/advogados** (metadados:
  classe, assuntos, órgão, movimentos). Quem promete parte via DataJud
  está usando campo que a API pública não expõe de forma confiável.
- DJEN **só aceita polo ativo/passivo**: terceiros interessados são
  encaminhados pelo PJe **no polo ativo** (manual DJEN do PJe/CSJT).
  Ou seja: "polo ativo no DJEN" ≠ necessariamente autor — marcar
  incerteza quando houver muitos destinatários no mesmo polo.
- DJEN bloqueia IP fora do Brasil (403) e tem limite de requisições;
  vários projetos relatam isso. Publicação antiga pode não existir
  (processo sem publicação no DJEN = sem partes por essa via).
- OAB no DJEN vem com sufixos variados (`123456`, `123456-O`, `123456/O`);
  normalizar antes de cruzar com a planilha do escritório.

## Achados reaproveitáveis

### 1. lucmolero/nanojud — MIT

- URL: https://github.com/lucmolero/nanojud
- Licença vista na página: **MIT**.
- O que faz: toolkit Python (API, CLI e MCP local) para eSAJ/TJSP,
  DataJud/CNJ e DJEN; comando `partes` ("partes e advogados por polo",
  via eSAJ/TJSP); declara explicitamente que **não contorna autenticação,
  senha, captcha ou segredo de justiça**; timeout/retry/backoff/rate
  limit, cache local, contratos tipados, testes com fixtures sanitizadas.
- Reaproveitável p/ Amora (Go+React, dados públicos): o **desenho** —
  separar fonte × normalizado × inferência, registrar origem de cada
  dado, envelope de divergências entre fontes; padrão de cliente DJEN/
  DataJud resiliente. O parser de partes é do eSAJ/TJSP (não TJBA/PJe),
  então não resolve a qualificação baiana; serve de referência de
  estrutura "parte + polo + advogado".
- Cuidado: status "beta público" declarado no README.

### 2. DeHor-Labs/mcp-juridico-brasil — MIT

- URL: https://github.com/DeHor-Labs/mcp-juridico-brasil
- Licença vista na página: **MIT**.
- O que faz: servidor MCP Python sobre DataJud (92 siglas de tribunais),
  consulta/movimentações/resumo/monitoramento e cálculo de prazos CPC;
  tools opcionais de Domicílio Judicial Eletrônico com credenciais
  próprias (listar intimações e confirmar leitura com gate duplo).
- Reaproveitável: catálogo de tribunais/aliases DataJud, padrões de
  consulta e de prazo; é a base que outros projetos citam. **Não traz
  partes** (DataJud) e a parte DJe exige credencial do advogado e tem
  efeito jurídico — fora do escopo "só dados públicos" da Amora; não
  reaproveitar a confirmação de leitura.

### 3. edilsonfs/datajud-mcp — MIT

- URL: https://github.com/edilsonfs/datajud-mcp
- Licença vista na página: **MIT** (código; dados DataJud sob
  Resolução CNJ 331/2020 e Portaria 160/2020, citados no README).
- O que faz: MCP Python p/ DataJud (91 tribunais), com ferramenta
  `descobrir_codigos` que encontra código TPU a partir do nome
  (ex.: "execução fiscal" → 1116 no README) e tabela honesta do que o
  DataJud **não** entrega (partes, advogados, teor, valor da causa).
- Reaproveitável: ideia/implementação de **resolução nome→código TPU**
  (útil p/ conferir classe/assunto da planilha do escritório no
  navegador) e a arquitetura enxuta (catálogo de tribunais, validação
  CNJ, cliente com retry em 429/5xx, resumo de resposta).

### 4. JoaoLuizRTelo/datajud-mcp — MIT

- URL: https://github.com/JoaoLuizRTelo/datajud-mcp
- Licença vista na página: **MIT**.
- O que faz: MCP TypeScript p/ DataJud, tools tipadas/validadas,
  normalização de datas/campos e **"TPU hints"**: cada movimento ganha
  explicação em linguagem simples do código TPU, porque o DataJud só
  devolve o nome-folha.
- Reaproveitável: o padrão de **explicar código TPU em linguagem
  simples** na ficha (classe/assunto/movimento) e o rate limit
  (120 req/min citado como teto dos termos de uso) com backoff.
  Não traz partes.

### 5. ThomasMoreAI/legal-skills-open — Apache-2.0 (skills SKILL.md)

- URL: https://github.com/ThomasMoreAI/legal-skills-open
- Licença vista na página: **Apache-2.0** (uso comercial permitido com
  atribuição; cada skill também declara licença no frontmatter —
  conferir a skill específica antes de copiar texto).
- O que faz: biblioteca aberta de skills jurídicas em formato SKILL.md;
  pasta `br/` com 15 plugins na tabela de cobertura do README. Nas
  buscas apareceram skills brasileiras de petição inicial com checklist
  de **qualificação das partes** (ex.: advocacia do consumidor:
  qualificação completa do cliente e do réu/fornecedor como campos
  obrigatórios antes de redigir; jurídico-advocacia: estrutura de
  petição incluindo qualificação das partes).
- Reaproveitável: **estrutura de checklist de qualificação** (campos
  obrigatórios, "não redigir/gerar sem confirmar", revisão humana) para
  desenhar a conferência planilha × DJEN e uma eventual skill própria
  da Amora. Não é código de parser nem tabela de papéis; qualidade é
  comunitária e o próprio README diz que não substitui advogado.

### 6. criptogus/juridico-open — MIT (skills + legislação)

- URL: https://github.com/criptogus/juridico-open
- Licença vista na página: **MIT** para código e skills próprios;
  acervo de leis (submódulo `ctresb/leis`) mantém condições próprias.
- O que faz: legislação brasileira versionada com busca local/MCP e
  skills por área (pesquisa, civil, trabalhista, consumidor etc.).
- Reaproveitável: formato das skills e a disciplina de **proveniência**
  (path/commit/hash/fonte oficial, "ausência de campo ≠ vigência").
  Não tem skill específica de qualificação/habilitação processual na
  lista do README — utilidade indireta.

## Fontes oficiais (não-GitHub, mas são a base certa)

### CNJ — Tabelas Processuais Unificadas / SGT

- https://www.cnj.jus.br/tabela-processuais-unificadas/
- O CNJ diz que o Sistema de Gestão das TPU tem consulta pública,
  versões anteriores e tabelas em **Excel e SQL**, além de consulta por
  **API**. WebService público documentado em
  https://www.cnj.jus.br/sgt/infWebService.php (funções de pesquisa por
  assuntos/movimentos/classes, detalhes, filhos, pais, última versão).
- Reaproveitável: **baixar a TPU da fonte oficial** e versionar no repo
  da Amora (classes/assuntos/movimentos/documentos), em vez de depender
  de dataset de terceiro. É da classe TPU (+ ramo/grau) que sai o
  rótulo do papel por polo.

### PJe/CSJT — tabela de tipos de parte

- https://pje.csjt.jus.br/manual/index.php?title=Tabelas_judiciais_-_Tipo_de_parte&oldid=32493
- Tabela padronizada com `id_tipo_parte`, descrição, tipo principal e
  flags `in_polo_ativo` / `in_polo_passivo` / outros participantes.
  Exemplos vistos: AUTOR (5, polo ativo), RÉU (6, polo passivo),
  ADVOGADO (7, ambos/outros), EXEQUENTE (37), EXECUTADO (38),
  RECLAMANTE (65), RECLAMADO (66), IMPETRANTE (35), IMPETRADO (36),
  AUTORIDADE COATORA (197, polo passivo), AMICUS CURIAE (183, outros),
  TERCEIRO INTERESSADO (10, outros), TESTEMUNHA (184, outros).
- Reaproveitável: **dicionário de papéis** para a tabela própria da
  Amora e para normalizar o que vier da planilha do escritório.
  Ressalva: várias linhas têm flag de polo vazia (ex.: exequente/
  executado, reclamante/reclamado na página lida) — não dá para gerar
  o mapeamento polo→papel só dela; precisa da regra por classe/ramo.

### DJEN/Comunica PJe — formato da comunicação

- Manual DJEN (PJe/CSJT): https://pje.csjt.jus.br/manual/index.php?title=DJEN
  (página de diff lida na busca) e manual SEEU/DJEN:
  https://docs.seeu.pje.jus.br/docs/manuais-acoes-sistema/manual_diario_justica_eletronico_djen
- Campos relevantes vistos: destinatários (partes) com nome e
  `polo` "A"/"P"; advogados com nome e número de OAB; o DJEN não tem
  polo de terceiros — terceiros interessados vão no polo ativo.
- Reaproveitável: é o **contrato de dados da qualificação** na Amora:
  parte = nome + polo; advogado = nome + OAB/UF; vínculo advogado↔parte
  não vem explícito na lista — inferir com cautela ou mostrar separado.

## Descartados explicitamente

| Projeto | URL | Motivo do descarte |
|---|---|---|
| JurisForce/jurisforce-tpu-cnj | https://github.com/JurisForce/jurisforce-tpu-cnj | Dados TPU bem organizados (8.844 itens, JSONL/CSV, hierarquia), mas licença dos **dados é CC BY-NC 4.0** e uso comercial é "licença separada sob consulta" (scripts de exemplo são MIT). Não embutir o dataset; usar TPU oficial do CNJ/SGT. Serve só como referência de formato (hierarquia[], glossário, justiças aplicáveis). |
| ACARVALHOSP/cnj-processual | https://github.com/ACARVALHOSP/cnj-processual | **PolyForm Noncommercial 1.0.0**: uso comercial/hospedar p/ terceiros exige licença separada. O README confirma o formato DJEN (`destinatarios: [{nome, polo: "A"}]`, `destinatarioadvogados` com OAB/UF) — fato útil, código não reaproveitável. |
| lucianumm/AuditorProcessual | https://github.com/lucianumm/AuditorProcessual | Skill de análise de autos/petição com badge **PolyForm Noncommercial 1.0.0** e arquivo `COMMERCIAL_LICENSE.md`. Fora por licença; além disso trabalha sobre autos enviados, não dados públicos. |
| luigiferrim/assistente-juridico | https://github.com/luigiferrim/assistente-juridico | README: **"Todos os direitos reservados… não há licença de uso, cópia ou redistribuição"** (portfólio). Bom desenho DJEN (dedup, triagem por regras, segredo só com iniciais), mas código não reutilizável. |
| usermontalvao/jurius-processos | https://github.com/usermontalvao/jurius-processos | **Sem licença** visível na página/raiz. Desenho DJEN→DataJud→vínculo é instrutivo (cliente sai dos destinatários do DJEN; vínculo só automático com nome exato único; homônimo vira sugestão p/ humano), mas sem licença não se copia código. |
| canalqb/capivaradigital-mcp | https://github.com/canalqb/capivaradigital-mcp | **OSINT por CPF** declarado (background check, quebra de máscara de CPF/CNJ, dossiê por documento) e sem arquivo de licença na raiz vista. Fora do escopo e da regra da Amora. |
| andrecccruz/juris-br-mcp | https://github.com/andrecccruz/juris-br-mcp | Diretórios de MCP descrevem como MIT e com DJEN+partes, mas a **página do GitHub retornou 404 em 19/12/2026** — não verificável na fonte; não citar licença nem reaproveitar até reaparecer. |

Nenhum solver de captcha foi incluído; os projetos mantidos declaram
não contornar captcha/autenticação (nanojud explicitamente) ou usam só
API pública (DataJud/DJEN).

## Sugestão de desenho p/ qualificação na Amora (síntese da pesquisa)

1. **Parte** = destinatário do DJEN (nome + polo A/P) da publicação mais
   recente/completa; **advogado** = `destinatarioadvogados` (nome +
   OAB/UF normalizada). Sem publicação no DJEN → ficha diz "partes não
   encontradas em publicação pública", sem inventar.
2. **Rótulo do papel** por tabela própria versionada:
   `(ramo/justiça, grau, classe TPU ou família de classe) → (rótulo polo
   ativo, rótulo polo passivo)`, usando o vocabulário da tabela de tipos
   de parte do PJe. Sem regra aplicável → "Polo ativo"/"Polo passivo".
   Exemplos de famílias a mapear: execução/cumprimento →
   exequente/executado; trabalhista → reclamante/reclamado; mandado de
   segurança → impetrante/impetrado (autoridade coatora é outro papel);
   conhecimento comum → autor/réu.
3. **Incerteza explícita**: terceiros podem vir no polo ativo do DJEN;
   homônimo na planilha ≠ mesma pessoa; vínculo advogado↔parte não é
   dado explícito. Marcar "conferir" em vez de afirmar — mesmo padrão
   de vínculo conservador visto nos projetos descartados por licença
   (ideia reaproveitável, código não).
4. **TPU versionada da fonte oficial** (SGT Excel/SQL/API) com data da
   versão na ficha; resolução nome→código p/ conferir a planilha no
   navegador (padrão do edilsonfs/datajud-mcp, MIT).
5. Atribuições: se copiar código/texto MIT/Apache-2.0, manter aviso de
   licença; dados DataJud/DJEN citar CNJ como fonte.

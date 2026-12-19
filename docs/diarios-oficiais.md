# Diários oficiais e publicações — mapa (19/12/2026)

Pensando como advogado: além do andamento, o que consome hora é achar
**publicação/intimação** — é dela que sai prazo. Este mapa registra as
fontes gratuitas consultáveis sem login/captcha, o que cada uma
entrega e onde estão os riscos. Incertezas marcadas com ⚠️.

Regra do portal que vale para todas: só dado público, captcha nunca
contornado, CPF/CNPJ/e-mail/telefone redigidos na exibição, e
publicação encontrada aqui **não é confirmação de leitura** nem
substitui o diário oficial — prazo se confere na fonte oficial.

## 1. DJEN — Diário de Justiça Eletrônico Nacional (CNJ) ✅ integrado

- **O que é:** instrumento oficial de publicação dos atos judiciais
  (Resolução CNJ 455/2022, alterada pela 569/2024). Substitui os
  diários eletrônicos dos tribunais para fins de intimação; prazo
  conta da publicação no DJEN (CPC art. 224).
- **Consulta pública:** API do Comunica PJe,
  `https://comunicaapi.pje.jus.br/api/v1/comunicacao`, com Swagger
  oficial em `https://comunicaapi.pje.jus.br/swagger`. Endpoints sem
  cadeado não exigem autenticação; os autenticados são exclusivos
  dos tribunais. Uso abusivo sujeito a bloqueio.
- **Busca:** por `numeroProcesso` (20 dígitos), `numeroOab`+`ufOab`,
  `nomeAdvogado`, `nomeParte`, `siglaTribunal`, período de
  disponibilização (`dataDisponibilizacaoInicio/Fim`, AAAA-MM-DD).
  `itensPorPagina` aceita 5 ou 100; algumas consultas têm teto de
  10.000 resultados.
- **Retorna:** tipo de comunicação (citação, intimação, edital,
  pauta…), data de disponibilização, tribunal, órgão, número do
  processo, classe, teor da comunicação, link do inteiro teor/
  certidão e destinatários — **inclui nomes de partes e advogados
  com OAB**, porque a intimação no DJEN os exige sob pena de
  nulidade (CPC art. 272).
- **Riscos/limites:** ⚠️ bloqueio geográfico relatado fora do Brasil
  (HTTP 403 neste ambiente de desenvolvimento) — validar de rede
  brasileira. Texto livre pode embutir CPF/e-mail: redigir sempre.
  Processo em sigilo não deve aparecer (Resolução CNJ 121/2010);
  mesmo assim o portal filtra pelo número exato e redige o trecho.
- **Decisão no portal:** integrado por número CNJ, em paralelo às
  outras fontes, com cache, timeout e degradação graciosa. Exibimos
  data, tribunal/órgão, tipo, trecho redigido e link oficial.
  **Não exibimos lista de partes/OAB** nesta fatia (decisão do Natã
  pendente — ver fim deste documento).

## 2. Diário Oficial da União (DOU) — Imprensa Nacional

- **Consulta:** leitura e busca gratuitas em `https://www.in.gov.br`
  (leitura do jornal e busca por termo/data/seção), sem cadastro
  para ler. ⚠️ Busca esteve em manutenção temporária em dez/2026.
- **Dados abertos:** INLABS (`https://inlabs.in.gov.br`) entrega
  XML/PDF das edições dos últimos 120 dias, mas **exige cadastro**
  (login) — fora do critério "sem login" para automação. Há ainda
  arquivos XML abertos por ano/mês em
  `https://www.in.gov.br/dados-abertos/base-de-dados/publicacoes-do-dou`
  (ZIP por seção), úteis para ingestão em lote, não para consulta
  pontual por número de processo.
- **Serve para:** atos federais (leis, portarias, editais, contratos).
  Processo judicial raramente está no DOU — não é fonte de intimação.
- **Decisão:** só link/manual por enquanto; sem integração.

## 3. Diário Oficial do Estado da Bahia (DOE-BA) — EGBA

- **Consulta:** Diário Oficial On-Line em
  `https://www.dool.egba.ba.gov.br` (endereço impresso nas edições),
  gratuito, edições e busca por palavra/data. Apresentação oficial:
  `https://www.ba.gov.br/egba/apresentacao-doe`.
- ⚠️ Sem API pública conhecida; automação exigiria raspar HTML/PDF.
- **Serve para:** atos do governo estadual, municípios, editais,
  licitações, concursos. Não é diário de intimação judicial.
- **Decisão:** mapeado, sem integração. Mesmo padrão vale para os
  DOE dos demais estados (cada um com seu portal, quase nenhum com
  API) — entrar um a um só com necessidade real.

## 4. DJE dos tribunais (ex.: TJBA)

- O DJe estadual do TJBA (`https://www.tjba.jus.br/portal/diario-da-justica-eletronico-dje/`)
  continua para atos administrativos e exceções; desde 2025, no
  Judiciário baiano, **o DJEN substitui o DJe para intimações**
  (Decreto Judiciário TJBA de mai/2025). Ou seja: para publicação
  processual, a fonte certa hoje é o DJEN (item 1), não o DJE local.
- Padrão nacional: tribunais migrando para o DJEN; DJE local vira
  administrativo/histórico. ⚠️ Ritmo varia por tribunal.

## 5. Querido Diário (Open Knowledge Brasil)

- **O que é:** projeto aberto que coleta e indexa **diários oficiais
  municipais** (executivo municipal), com API pública gratuita e
  sem chave: documentação em `https://api.queridodiario.ok.org.br/docs`,
  busca por termo, município (código IBGE) e período. Código MIT,
  dados CC-BY.
- **Serve para:** atos municipais (licitações, nomeações, editais da
  prefeitura). Não cobre diário de justiça nem processo judicial.
- **Decisão:** mapeado como fonte futura de "publicações municipais"
  por termo; não entra na consulta por número CNJ.

## 6. Outras fontes relevantes (não integradas)

- **Domicílio Judicial Eletrônico (CNJ):** citações/intimações
  pessoais — exige gov.br ouro/certificado. Fora do escopo público;
  nunca automatizar login nem confirmar leitura (tem efeito jurídico
  e inicia prazo).
- **Jus.br/PDPJ:** consulta unificada e "minhas comunicações" com
  login gov.br ouro/certificado. Fora do escopo.
- **PNCP** (contratações públicas) e diários de câmaras/assembleias:
  úteis para editais, não para andamento/intimação processual.

## Resumo da decisão

| Fonte | Sem login/captcha | Busca por CNJ | Integração |
|---|---|---|---|
| DJEN/CNJ | Sim (API pública) | Sim | ✅ agora |
| DOU/INLABS | Leitura sim; dados abertos com cadastro | Não | Link manual |
| DOE-BA e estaduais | Leitura sim; sem API | Não | Mapeado |
| DJE tribunais | Leitura sim | Parcial | Substituído pelo DJEN |
| Querido Diário | Sim (API aberta) | Não (termo/município) | Futuro |

## Decisão que falta do Natã

A publicação do DJEN traz nomes de partes e advogados/OAB (é
obrigatório na intimação). Hoje o portal mostra só trecho redigido,
sem lista de partes/OAB. Ele decide: manter assim (mais privacidade,
menos risco) ou exibir partes/OAB como vêm no diário oficial (mais
útil para advogado conferir se a intimação é dele).

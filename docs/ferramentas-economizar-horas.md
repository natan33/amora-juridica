# Ferramentas gratuitas/open source para economizar horas no jurídico

Pesquisa de 19/12/2026 (GitHub + web), critério: só fonte pública/
oficial ou open source; nada que burle captcha/login ou viole
termos. Sem licença confirmada = não reaproveitar código, só ideia.

## Vale olhar

| Nome | Link | O que faz | Licença/custo | Reaproveitar/inspirar | Descartar |
|---|---|---|---|---|---|
| DataJud (CNJ) | https://www.cnj.jus.br/sistemas/datajud/api-publica/ | Capa + movimentações de todo o Judiciário | Grátis; 120 req/min; uso não comercial sem autorização | Já é nossa fonte principal | Vender/redistribuir a base |
| DJEN (CNJ) | https://comunicaapi.pje.jus.br/api/v1/comunicacao | Publicações com texto, partes, OAB | Grátis, leitura pública; bloqueia IP fora do BR | Complementar a ficha: últimas publicações | Confirmar leitura de intimação (efeito jurídico) |
| juscraper | https://github.com/jtrecenti/juscraper | Raspador Python de tribunais/DataJud/DJEN | MIT | Modelo de status por tribunal (ok/bloqueado captcha); referência de fontes sem captcha | JusBR/PDPJ com login gov.br; raspagem pesada de datacenter |
| NanoJud | https://github.com/lucmolero/nanojud | eSAJ/TJSP + DataJud + DJEN, CLI/MCP | MIT (beta) | Envelope com fonte/data/divergências entre fontes | Tratar como fonte oficial |
| mcp-juridico-brasil | https://github.com/DeHor-Labs/mcp-juridico-brasil | DataJud + cálculo de prazo CPC | MIT | Lógica de prazo (reimplementar em Go) | Domicílio Judicial/confirmar leitura |
| juris-br-mcp | https://github.com/andrecccruz/juris-br-mcp | DataJud + DJEN consolidados | MIT | Roteiro da tela: movimentações + publicações + aviso de atraso | Busca por nome da parte (homônimos) |
| pydatajud | https://pypi.org/project/pydatajud/ | Verificação em lote de novidades no DataJud | Licença não confirmada | Conceito: checar quem mudou antes de baixar detalhe (alertas baratos) | Copiar código sem licença |
| validation-br | https://github.com/klawdyo/validation-br | Validação CNJ em JS/TS | MIT (conferir pacote) | Validação/máscara no React (já temos a nossa) | Confiar só no front |
| Gestão Legal UFMG | https://github.com/LabP2/gestaolegal | Gestão p/ assistências judiciárias + monitoramento DJEN | AGPL-3.0 | Fluxo: publicação vira pendência/prazo | Copiar código AGPL sem aceitar a licença |
| Rito | https://github.com/matheusmongarde/rito | Sistema de escritório self-hosted | MIT | Benchmark de UX ("radar" do dia) | Usar como base: novo demais, dado sigiloso |
| leis-mcp | https://github.com/mazulo/leis-mcp | Legislação exata com fonte | MIT | Padrão de citar lei com fonte/vigência | Embutir o acervo no MVP |
| TPU CNJ | https://www.tjdft.jus.br/pje/tabelasprocessuaisunificadas | Tabelas de classes/assuntos/movimentos | Oficial pública | Traduzir código → nome legível, agrupar movimentos | Espelho de terceiro sem conferir versão (dataset CC BY-NC não entra) |
| LexML | https://www.lexml.gov.br/ | Leis e jurisprudência oficiais | Público gratuito | Link de saída contextual | Scraping em massa |
| BrasilAPI feriados | https://brasilapi.com.br/api/feriados/v1 | Feriados nacionais em JSON | MIT, sem SLA | Alimentar cálculo de prazo com cache + fallback próprio | Depender em runtime |
| STJ Dados Abertos | https://dadosabertos.web.stj.jus.br/dataset/?license_id=cc-by | Acórdãos/decisões em JSON/CSV | CC-BY | Fase 2: ementa oficial do STJ | Baixar a base no MVP |

## Descartados explicitamente

- **Solver de captcha de tribunal** (qualquer um): viola a regra do
  projeto e pode violar termos dos tribunais. Captcha = parar ou
  humano resolve no modo assistido.
- **ACARVALHOSP/cnj-processual** e **lucianumm/AuditorProcessual**:
  PolyForm Noncommercial — hospedar para terceiros exige licença
  separada. Só inspiração.
- **OSINT judicial / background check por CPF**: risco LGPD e fora
  do propósito. Portal por número público não vira investigação
  de pessoa.
- **Login gov.br/Jus.br/PDPJ automatizado**: acesso do próprio
  advogado, nunca do portal.

## Roadmap priorizado

1. **DataJud + DJEN como par oficial** — movimentações de um lado,
   texto da publicação do outro, com fonte e frescor visíveis.
   Maior ganho de horas sem risco jurídico. (Cuidado: hoje o portal
   não exibe partes; DJEN traz partes/OAB — decidir com o dono o
   que mostrar.)
2. **Prazo processual bem-feito** — calculadora CPC em dias úteis
   com contagem dia a dia, recesso 20/12–20/01, feriados nacionais
   e campo de feriados locais, sempre como estimativa conferível.
   Transforma "consulta" em "não perco prazo".
3. **Monitoramento por delta + alerta** — salvar números, checar em
   lote quem mudou (respeitando 120 req/min do DataJud) e avisar só
   quando mexer. Resumo com IA só depois, ancorado na fonte e
   rotulado.

## Incorporado já nesta rodada

- Modo assistido do RPA (humano resolve o captcha) — ver
  `rpa/README.md`.
- Mapa de portais com status por fonte — ver
  `docs/mapa-portais-juridicos.md`.
- Calculadora de prazo no backend Go (`GET /api/prazo`), dias úteis
  CPC com feriados nacionais e recesso, como estimativa conferível.
  Tela no front fica para a próxima rodada.

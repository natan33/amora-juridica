# Ficha completa e planilha do escritório

Objetivo: economizar horas de conferência manual. Escritório trabalha
com base em Excel e lê a publicação inteira; o portal junta a planilha
(local) com as fontes públicas e mostra tudo que identifica o
processo, marcando o que falta e o que diverge. Sem métrica de
economia inventada: o fluxo-alvo é trocar a conferência processo a
processo (que pode consumir o dia) por consulta em lote com revisão
só das divergências.

## Campos e origem

| Campo | Origem |
|---|---|
| Número do processo | consulta / planilha |
| Pasta, ID do cliente, cliente, qualificação, responsável, advogado contrário | só planilha do escritório (fonte pública não tem) |
| Comarca | planilha do escritório (precedência) ou base nacional CNJ: município do órgão julgador resolvido pelo código IBGE de 7 dígitos ou pelo nome do órgão validado na tabela oficial de municípios do IBGE (embutida no backend) |
| Tribunal, grau, vara/turma (órgão julgador), classe, assunto, data de ajuizamento, última movimentação | DataJud/CNJ |
| Partes (nome + polo normalizado + **papel provável**), advogado(s) com OAB, última publicação, teor completo | publicação pública do DJEN (como no diário); papel é inferência pela classe do DataJud, rotulada "publicação DJEN + inferência pela classe", nunca fato — ver `docs/qualificacao-processo.md` §11 |
| Última movimentação (Bahia) | consulta pública TJBA/PJe ou RPA assistido |
| CPF/CNPJ | só planilha; **mascarado na tela** (`12.***.***/****-90`), volta como veio apenas na exportação, que é arquivo do próprio escritório gerado no navegador |

Campo sem fonte aparece como **"não informado na fonte pública"** em
vez de sumir. CPF/CNPJ/e-mail/telefone são redigidos inclusive dentro
do teor da publicação; partes/OAB aparecem como constam do diário
oficial (decisão do Natã). Processo sigiloso nunca é exibido.

## Planilha do escritório

- Importa `.xlsx` (primeira aba) ou `.csv` (`;` ou `,`), cabeçalho na
  primeira linha, até 500 linhas. Colunas reconhecidas com tolerância
  a acento/caixa/variação: pasta, número do processo/CNJ, cliente,
  ID cliente, vara/turma, comarca, qualificação, CPF/CNPJ,
  responsável, advogado, advogado contrário, partes.
- **A planilha nunca sai do navegador.** Só o número de cada processo
  vai à consulta pública, um por vez, no ritmo do rate limit da API
  (10/min por IP, protege DataJud/DJEN), com progresso, botão de
  parar e reaproveitamento de número repetido.
- Lista com busca/filtro; clicar no número abre a ficha completa da
  linha (planilha + fontes públicas) e as divergências.
- Divergências marcadas: vara da planilha ≠ órgão da fonte, comarca
  ausente no órgão, cliente fora das partes da publicação, advogado
  diferente do da publicação, qualificação da planilha (normalizada
  pelas regras do odisseu-agente: Reqte.→Requerente, "exec." ambíguo
  → revisar) em conflito com o papel provável do cliente no DJEN,
  número inválido, não encontrado.
- Exportação `.xlsx`/CSV gerada no navegador: todas as colunas
  originais + status, última movimentação, última publicação e
  divergências. Célula com cara de fórmula é neutralizada.

## Publicação inteira

Teor completo expansível ("Ler a publicação inteira"), botão copiar e
link oficial, com aviso de que publicação **não é confirmação de
leitura** e prazo se confere no diário oficial/advogado.

## Limitações honestas

- Pasta/ID/cliente/qualificação/responsável não existem em
  fonte pública: sem planilha, aparecem como não informados.
- Comarca da fonte pública é o município do órgão julgador: o
  DataJud nem sempre manda o código IBGE de 7 dígitos (ex.: TRF1
  mandou 5128 para Tefé/AM, órgão "Tefé"), então o nome do órgão
  é validado na tabela do IBGE e nada é inventado; nome repetido
  em várias UFs volta sem UF. Sem resolução, continua
  "não informado na fonte pública".
- Fila grande demora por desenho (rate limit das fontes públicas):
  100 processos ≈ 11 minutos. Número repetido não reconsulta.
- DJEN/DataJud ao vivo ainda precisam de confirmação em rede
  brasileira; schema do DJEN é tratado com variantes tolerantes.

// Importação da planilha do escritório — 100% no navegador.
// Nada da planilha é enviado ao servidor: só o número do processo
// vai à consulta pública, um por vez, como na consulta individual.

export interface LinhaPlanilha {
  indice: number;
  original: Record<string, string>;
  pasta: string;
  numero: string;
  cliente: string;
  idCliente: string;
  vara: string;
  turma: string;
  comarca: string;
  qualificacao: string;
  documento: string; // CPF/CNPJ como veio; exibição é mascarada
  responsavel: string;
  advogado: string;
  advogadoContrario: string;
  partes: string;
}

export const LIMITE_LINHAS = 500;

type Campo = Exclude<keyof LinhaPlanilha, "indice" | "original">;

// Cabeçalhos tolerantes a acento/caixa/variação, no espírito do
// normalizador de habilitação do odisseu-agente.
const ALIASES: Record<Campo, string[]> = {
  numero: ["numero do processo", "numero processo", "processo", "cnj",
    "numero cnj", "n processo", "num processo", "processo cnj"],
  pasta: ["pasta", "numero da pasta", "n pasta", "cod pasta", "codigo pasta"],
  cliente: ["cliente", "nome do cliente", "nome cliente", "razao social"],
  idCliente: ["id cliente", "id do cliente", "codigo cliente",
    "cod cliente", "codigo do cliente"],
  vara: ["vara", "nome da vara", "vara turma", "orgao julgador", "orgao",
    "juizo", "nome vara turma"],
  turma: ["turma", "numero da turma", "n turma", "numero turma",
    "numero vara turma", "n vara turma"],
  comarca: ["comarca", "cidade", "municipio"],
  qualificacao: ["qualificacao", "qualificacao da parte", "polo", "posicao"],
  documento: ["cnpj", "cpf", "cpf cnpj", "cnpj cpf", "documento",
    "documento cliente"],
  responsavel: ["responsavel", "responsavel interno", "colaborador",
    "dono da pasta"],
  advogado: ["advogado", "advogado do processo", "advogado responsavel",
    "advogado cliente", "nosso advogado"],
  advogadoContrario: ["advogado contrario", "advogado adverso",
    "advogado da parte contraria", "adv contrario"],
  partes: ["partes", "parte contraria", "contrario", "requerido",
    "requerente", "autor", "reu"],
};

export function normalizarCabecalho(texto: string): string {
  return texto
    .normalize("NFD").replace(/[\u0300-\u036f]/g, "")
    .toLowerCase().replace(/[^a-z0-9]+/g, " ").trim();
}

function campoDoCabecalho(cabecalho: string): Campo | undefined {
  const norm = normalizarCabecalho(cabecalho);
  for (const [campo, aliases] of Object.entries(ALIASES) as [Campo, string[]][]) {
    if (aliases.includes(norm)) return campo;
  }
  return undefined;
}

export interface Importacao {
  linhas: LinhaPlanilha[];
  colunas: string[];
  reconhecidas: string[];
  truncado: boolean;
}

// linhasBrutas: primeira linha é o cabeçalho (como nas bases Excel
// dos escritórios). Linhas totalmente vazias são ignoradas.
export function mapearLinhas(linhasBrutas: unknown[][]): Importacao {
  const texto = (v: unknown) =>
    v === null || v === undefined ? "" :
    v instanceof Date ? v.toISOString().slice(0, 10) : String(v).trim();
  const cabecalhos = (linhasBrutas[0] ?? []).map(texto);
  const campos = cabecalhos.map(campoDoCabecalho);
  const reconhecidas = cabecalhos.filter((_, i) => campos[i]);
  const linhas: LinhaPlanilha[] = [];
  let truncado = false;
  for (let i = 1; i < linhasBrutas.length; i++) {
    const bruta = linhasBrutas[i].map(texto);
    if (bruta.every((c) => c === "")) continue;
    if (linhas.length >= LIMITE_LINHAS) { truncado = true; break; }
    const linha: LinhaPlanilha = {
      indice: linhas.length + 1, original: {},
      pasta: "", numero: "", cliente: "", idCliente: "", vara: "",
      turma: "", comarca: "", qualificacao: "", documento: "",
      responsavel: "", advogado: "", advogadoContrario: "", partes: "",
    };
    cabecalhos.forEach((cab, j) => {
      if (cab) linha.original[cab] = bruta[j] ?? "";
      const campo = campos[j];
      if (campo && !linha[campo]) linha[campo] = bruta[j] ?? "";
    });
    linhas.push(linha);
  }
  return { linhas, colunas: cabecalhos.filter(Boolean), reconhecidas, truncado };
}

// CSV com ; ou , (Excel brasileiro costuma usar ;), aspas e BOM.
export function analisarCSV(conteudo: string): string[][] {
  const texto = conteudo.replace(/^\uFEFF/, "");
  const primeira = texto.split(/\r?\n/, 1)[0] ?? "";
  const delimitador = (primeira.match(/;/g)?.length ?? 0) >=
    (primeira.match(/,/g)?.length ?? 0) ? ";" : ",";
  const linhas: string[][] = [];
  let linha: string[] = [], celula = "", emAspas = false;
  for (let i = 0; i < texto.length; i++) {
    const c = texto[i];
    if (emAspas) {
      if (c === '"' && texto[i + 1] === '"') { celula += '"'; i++; }
      else if (c === '"') emAspas = false;
      else celula += c;
    } else if (c === '"') emAspas = true;
    else if (c === delimitador) { linha.push(celula); celula = ""; }
    else if (c === "\n" || c === "\r") {
      if (c === "\r" && texto[i + 1] === "\n") i++;
      linha.push(celula); celula = "";
      linhas.push(linha); linha = [];
    } else celula += c;
  }
  if (celula !== "" || linha.length) { linha.push(celula); linhas.push(linha); }
  return linhas;
}

export async function importarArquivo(arquivo: File): Promise<Importacao> {
  const nome = arquivo.name.toLowerCase();
  if (nome.endsWith(".csv") || arquivo.type.includes("csv")) {
    return mapearLinhas(analisarCSV(await arquivo.text()));
  }
  if (nome.endsWith(".xlsx")) {
    const { readSheet } = await import("read-excel-file/browser");
    const linhas = await readSheet(arquivo); // primeira aba
    return mapearLinhas(linhas as unknown[][]);
  }
  throw new Error("Formato não aceito. Envie a planilha em .xlsx ou .csv.");
}

// ---- Exportação (gerada no navegador) ----

export interface ItemExportavel {
  linha: LinhaPlanilha;
  status: string;
  ultimaMovimentacao: string;
  ultimaPublicacao: string;
  divergencias: string[];
}

const COLUNAS_PORTAL = [
  "Portal: status da consulta",
  "Portal: última movimentação",
  "Portal: última publicação (DJEN)",
  "Portal: divergências planilha × fonte pública",
];

export function montarExportacao(
  itens: ItemExportavel[], colunasOriginais: string[],
): string[][] {
  const cabecalho = [...colunasOriginais, ...COLUNAS_PORTAL];
  const linhas = itens.map((item) => [
    ...colunasOriginais.map((c) => item.linha.original[c] ?? ""),
    item.status, item.ultimaMovimentacao, item.ultimaPublicacao,
    item.divergencias.join(" | "),
  ]);
  return [cabecalho, ...linhas];
}

// Protege contra injeção de fórmula ao abrir no Excel.
function celulaSegura(valor: string): string {
  return /^[=+\-@\t]/.test(valor) ? "'" + valor : valor;
}

export function gerarCSV(linhas: string[][]): string {
  const escapar = (v: string) =>
    '"' + celulaSegura(v).replace(/"/g, '""') + '"';
  return "\uFEFF" + linhas.map((l) => l.map(escapar).join(";")).join("\r\n");
}

function baixar(blob: Blob, nome: string) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url; a.download = nome; a.click();
  setTimeout(() => URL.revokeObjectURL(url), 5000);
}

export function baixarCSV(linhas: string[][]) {
  baixar(new Blob([gerarCSV(linhas)], { type: "text/csv;charset=utf-8" }),
    "portal-processos-resultado.csv");
}

export async function baixarXlsx(linhas: string[][]) {
  const { default: escreverXlsx } = await import("write-excel-file/browser");
  const dados = linhas.map((linha, i) =>
    linha.map((valor) => ({
      value: celulaSegura(valor), type: String,
      ...(i === 0 ? { fontWeight: "bold" as const } : {}),
    })));
  await escreverXlsx(dados).toFile("portal-processos-resultado.xlsx");
}

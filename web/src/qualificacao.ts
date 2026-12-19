// Normalização da qualificação da planilha do escritório, reusando as
// regras do odisseu-agente (normalizacao_habilitacao.py): abreviação
// inequívoca expande, ambíguo vira "revisar", nunca se chuta. Roda só
// no navegador, como o resto da conferência da planilha.

export interface QualificacaoRevisada {
  original: string;
  sugestao: string; // "" quando revisar
  situacao: "ok" | "ajustado" | "revisar";
  motivos: string[];
}

const PLACEHOLDERS = new Set(["", "-", "--", "0", "–", "—", "n/a", "na", "null", "none"]);
const ABREVIACOES: Record<string, string> = {
  "reqte.": "Requerente",
  "reqdo.": "Requerido",
  "reqda.": "Requerida",
  "exeqte.": "Exequente",
  "exectdo.": "Executado",
  "exectda.": "Executada",
};
// "exec." pode ser exequente ou executado: ambíguo de propósito.
const AMBIGUAS = new Set(["exec.", "autor/réu", "reu/autor", "autor/reu", "réu/autor"]);
const PARTICULAS = new Set(["de", "da", "do", "das", "dos", "e"]);

function titulo(texto: string): string {
  const letras = [...texto].filter((c) => /[a-zà-ÿ]/i.test(c));
  const tudoMaiuscula = letras.every((c) => c === c.toUpperCase());
  const tudoMinuscula = letras.every((c) => c === c.toLowerCase());
  if (!letras.length || (!tudoMaiuscula && !tudoMinuscula)) return texto;
  return texto.split(" ").map((palavra, i) =>
    i > 0 && PARTICULAS.has(palavra.toLowerCase())
      ? palavra.toLowerCase()
      : palavra.charAt(0).toUpperCase() + palavra.slice(1).toLowerCase(),
  ).join(" ");
}

export function normalizarQualificacao(valor: string): QualificacaoRevisada {
  const original = (valor ?? "").trim();
  if (PLACEHOLDERS.has(original.toLowerCase())) {
    return { original, sugestao: "", situacao: "revisar",
      motivos: ["qualificação vazia ou placeholder"] };
  }
  if (AMBIGUAS.has(original.toLowerCase())) {
    return { original, sugestao: "", situacao: "revisar",
      motivos: [`"${original}" é ambíguo; confirmar a qualificação`] };
  }
  const limpo = original.replace(/\s+/g, " ").replace(/[\s,;-]+$/, "").trim();
  const expandida = ABREVIACOES[limpo.toLowerCase()];
  const sugestao = expandida ?? titulo(limpo);
  const motivos = expandida ? ["abreviação expandida"]
    : sugestao !== original ? ["espaços/caixa ajustados"] : [];
  return { original, sugestao,
    situacao: sugestao !== original ? "ajustado" : "ok", motivos };
}

// Família de papel + polo esperado, para comparar a qualificação da
// planilha com o papel provável vindo do DJEN+classe. Sinônimos da
// mesma família (autor≈requerente) não são divergência.
const FAMILIAS: Record<string, { familia: string; polo: "ativo" | "passivo" }> = {};
for (const [familia, ativo, passivo] of [
  ["conhecimento", ["autor", "autora", "requerente", "demandante"],
    ["réu", "ré", "requerido", "requerida", "demandado", "demandada"]],
  ["execução", ["exequente"], ["executado", "executada"]],
  ["trabalhista", ["reclamante"], ["reclamado", "reclamada"]],
  ["mandado de segurança/habeas corpus", ["impetrante"], ["impetrado", "impetrada"]],
  ["recurso", ["apelante", "agravante", "recorrente", "embargante"],
    ["apelado", "apelada", "agravado", "agravada", "recorrido", "recorrida",
     "embargado", "embargada"]],
  ["penal privada", ["querelante"], ["querelado", "querelada"]],
] as const) {
  for (const p of ativo) FAMILIAS[p] = { familia, polo: "ativo" };
  for (const p of passivo) FAMILIAS[p] = { familia, polo: "passivo" };
}

export function familiaDoPapel(papel: string):
  { familia: string; polo: "ativo" | "passivo" } | undefined {
  // Papel provável vem em forma neutra ("autor(a)", "réu(ré)",
  // "impetrado(a) — autoridade coatora"): pega a primeira palavra.
  const base = papel.toLowerCase().split(/[\s(/—-]/)[0].trim();
  return FAMILIAS[base] ?? FAMILIAS[papel.toLowerCase().trim()];
}

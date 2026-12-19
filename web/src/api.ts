export interface Explicacao {
  valido: boolean;
  numero_formatado?: string;
  resumo?: string;
  ano_ajuizamento?: number;
  ramo_justica?: string;
  tribunal?: string;
  erro?: string;
}

export interface Movimentacao {
  data_hora?: string;
  nome: string;
}

export interface Processo {
  tribunal?: string;
  grau?: string;
  classe?: string;
  assuntos?: string[];
  orgao_julgador?: string;
  comarca?: string;
  comarca_origem?: string;
  codigo_municipio_ibge?: string;
  sistema?: string;
  formato?: string;
  data_ajuizamento?: string;
  ultima_atualizacao_base?: string;
  total_movimentacoes: number;
  ultima_movimentacao?: Movimentacao;
  movimentacoes: Movimentacao[];
}

export interface FontePortal {
  ok: boolean;
  status: string;
  url_consulta: string;
  total_movimentacoes?: number;
  ultima_movimentacao?: Movimentacao;
  movimentacoes?: Movimentacao[];
  erro?: string;
}

export interface Destinatario {
  nome?: string;
  polo?: string; // normalizado: "polo ativo" | "polo passivo"
  polo_original?: string; // rótulo como veio da publicação ("A", "ATIVO")
  papel_provavel?: string; // inferência pela classe, nunca fato
  papel_origem?: string;
  papel_incerteza?: string;
  revisar?: boolean;
  advogados?: string[];
}

export interface Publicacao {
  data?: string;
  tribunal?: string;
  orgao?: string;
  tipo?: string;
  trecho?: string;
  texto?: string; // teor completo, redigido só em documento/e-mail/telefone
  link?: string;
  destinatarios?: Destinatario[];
}

export interface RespostaProcesso {
  explicacao: Explicacao;
  encontrado: boolean;
  processo?: Processo;
  tjba?: FontePortal;
  rpa?: FontePortal;
  publicacoes?: Publicacao[];
  fontes: Record<string, string>;
  avisos: string[];
  consultado_em?: string;
  comparacao?: { diferenca_dias?: number; fonte_mais_recente?: string };
}

// Vazio = mesma origem (Docker serve front+back juntos).
// Front separado (ex.: Cloudflare Pages): VITE_API_URL=https://api...
const BASE = (import.meta.env.VITE_API_URL ?? "").replace(/\/$/, "");

const ERRO_SIMPLES =
  "Não conseguimos consultar agora. Confira sua internet e tente de novo em alguns minutos.";

export async function consultarProcesso(
  numero: string,
): Promise<RespostaProcesso> {
  const controlador = new AbortController();
  const relogio = setTimeout(() => controlador.abort(), 60000);
  try {
    const resposta = await fetch(
      `${BASE}/api/processo?numero=${encodeURIComponent(numero)}`,
      { signal: controlador.signal },
    );
    let corpo: (RespostaProcesso & { erro?: string }) | null = null;
    try {
      corpo = (await resposta.json()) as RespostaProcesso & { erro?: string };
    } catch {
      corpo = null; // ex.: 502 HTML de proxy — nunca mostrar cru
    }
    if (!corpo || (!resposta.ok && !corpo.explicacao)) {
      throw new Error(
        resposta.status === 429
          ? "Muitas consultas seguidas. Espere um minuto e tente de novo."
          : ERRO_SIMPLES,
      );
    }
    return corpo;
  } catch (e) {
    if (e instanceof Error && e.message !== ERRO_SIMPLES &&
        !e.message.startsWith("Muitas consultas")) {
      throw new Error(ERRO_SIMPLES);
    }
    throw e;
  } finally {
    clearTimeout(relogio);
  }
}

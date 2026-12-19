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
  data_ajuizamento?: string;
  ultima_atualizacao_base?: string;
  total_movimentacoes: number;
  ultima_movimentacao?: Movimentacao;
  movimentacoes: Movimentacao[];
}

export interface RespostaProcesso {
  explicacao: Explicacao;
  encontrado: boolean;
  processo?: Processo;
  tjba?: {
    ok: boolean;
    status: string;
    url_consulta: string;
    total_movimentacoes?: number;
    ultima_movimentacao?: Movimentacao;
    movimentacoes?: Movimentacao[];
    erro?: string;
  };
  fontes: Record<string, string>;
  avisos: string[];
}

// Vazio = mesma origem (Docker serve front+back juntos).
// Front separado (ex.: Cloudflare Pages): VITE_API_URL=https://api...
const BASE = import.meta.env.VITE_API_URL ?? "";

export async function consultarProcesso(
  numero: string,
  sinal?: AbortSignal,
): Promise<RespostaProcesso> {
  const resposta = await fetch(
    `${BASE}/api/processo?numero=${encodeURIComponent(numero)}`,
    { signal: sinal },
  );
  const corpo = (await resposta.json()) as RespostaProcesso & { erro?: string };
  if (!resposta.ok && !corpo.explicacao) {
    throw new Error(corpo.erro ?? "Não conseguimos consultar agora.");
  }
  return corpo;
}

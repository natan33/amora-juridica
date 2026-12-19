// Ficha completa do processo: junta planilha do escritório (local)
// + fontes públicas, sempre dizendo a origem de cada campo. Campo
// sem fonte aparece como "não informado na fonte pública" — a equipe
// precisa saber o que falta, não adivinhar. Nada é inventado.
import type { RespostaProcesso } from "./api";
import type { LinhaPlanilha } from "./planilha";
import { familiaDoPapel, normalizarQualificacao } from "./qualificacao";

export const NAO_INFORMADO = "não informado na fonte pública";

export interface CampoFicha {
  rotulo: string;
  valor: string;
  origem: string;
}

function normalizar(texto: string): string {
  return texto.normalize("NFD").replace(/[\u0300-\u036f]/g, "")
    .toLowerCase().replace(/[^a-z0-9]+/g, " ").trim();
}

// CPF/CNPJ nunca inteiro na tela: mostra só o começo/fim para a
// equipe conferir se é o documento certo. Na exportação (arquivo do
// próprio escritório, gerado no navegador) volta como veio.
export function mascararDocumento(documento: string): string {
  const d = documento.replace(/\D/g, "");
  if (d.length === 11) return `***.${d.slice(3, 6)}.***-${d.slice(9)}`;
  if (d.length === 14) return `${d.slice(0, 2)}.***.***/****-${d.slice(12)}`;
  return documento ? "***" : "";
}

function unicos(valores: (string | undefined)[]): string[] {
  return [...new Set(valores.map((v) => v?.trim()).filter(Boolean) as string[])];
}

export function partesDaPublicacao(r: RespostaProcesso): string[] {
  return unicos((r.publicacoes ?? []).flatMap((p) =>
    (p.destinatarios ?? []).map((d) => {
      if (!d.nome) return undefined;
      const papel = d.papel_provavel
        ? `papel provável: ${d.papel_provavel}` : "papel não inferido — revisar";
      const polo = d.polo ? `, ${d.polo}` : "";
      return `${d.nome} (${papel}${polo})`;
    })));
}

export function advogadosDaPublicacao(r: RespostaProcesso): string[] {
  return unicos((r.publicacoes ?? []).flatMap((p) =>
    (p.destinatarios ?? []).flatMap((d) => d.advogados ?? [])));
}

function ultimaMovimentacao(r: RespostaProcesso): string {
  const mov = r.processo?.ultima_movimentacao ??
    r.tjba?.ultima_movimentacao ?? r.rpa?.ultima_movimentacao;
  if (!mov) return "";
  return mov.data_hora ? `${mov.nome} (${mov.data_hora.slice(0, 10)})` : mov.nome;
}

function ultimaPublicacao(r: RespostaProcesso): string {
  const pub = r.publicacoes?.[0];
  if (!pub) return "";
  return [pub.data?.slice(0, 10), pub.tipo, pub.orgao].filter(Boolean).join(" · ");
}

function campoQualificacao(linha?: LinhaPlanilha): CampoFicha {
  if (!linha?.qualificacao) {
    return { rotulo: "Qualificação", valor: NAO_INFORMADO, origem: "—" };
  }
  const q = normalizarQualificacao(linha.qualificacao);
  if (q.situacao === "revisar") {
    return { rotulo: "Qualificação",
      valor: `${q.original} (revisar: ${q.motivos.join("; ")})`,
      origem: "planilha do escritório" };
  }
  return { rotulo: "Qualificação", valor: q.sugestao,
    origem: q.situacao === "ajustado"
      ? `planilha do escritório (normalizada; original: "${q.original}")`
      : "planilha do escritório" };
}

export function montarFicha(
  r: RespostaProcesso, linha?: LinhaPlanilha,
): CampoFicha[] {
  const p = r.processo;
  const partes = partesDaPublicacao(r);
  const advogados = advogadosDaPublicacao(r);
  const campo = (rotulo: string, valor: string, origem: string): CampoFicha =>
    ({ rotulo, valor: valor || NAO_INFORMADO, origem: valor ? origem : "—" });
  const daPlanilha = (rotulo: string, valor?: string) =>
    campo(rotulo, valor ?? "", "planilha do escritório");
  return [
    campo("Número do processo", r.explicacao.numero_formatado ?? linha?.numero ?? "", "consulta"),
    daPlanilha("Pasta", linha?.pasta),
    daPlanilha("ID do cliente", linha?.idCliente),
    daPlanilha("Cliente", linha?.cliente),
    campo("Tribunal", p?.tribunal ?? r.explicacao.tribunal ?? "", "DataJud/CNJ"),
    campo("Grau", p?.grau ?? "", "DataJud/CNJ"),
    campo("Vara/Turma (órgão julgador)",
      p?.orgao_julgador ?? linha?.vara ?? "",
      p?.orgao_julgador ? "DataJud/CNJ" : "planilha do escritório"),
    campo("Comarca",
      linha?.comarca || p?.comarca || "",
      linha?.comarca ? "planilha do escritório"
        : (p?.comarca_origem ?? "base nacional CNJ")),
    campo("Classe", p?.classe ?? "", "DataJud/CNJ"),
    campo("Assunto", p?.assuntos?.join(", ") ?? "", "DataJud/CNJ"),
    campoQualificacao(linha),
    campo("CPF/CNPJ", linha?.documento ? mascararDocumento(linha.documento) : "",
      "planilha do escritório (mascarado na tela)"),
    daPlanilha("Responsável", linha?.responsavel),
    campo("Advogado(s) do processo",
      linha?.advogado || advogados.join("; "),
      linha?.advogado ? "planilha do escritório" : "publicação DJEN"),
    daPlanilha("Advogado contrário", linha?.advogadoContrario),
    campo("Partes", linha?.partes || partes.join("; "),
      linha?.partes ? "planilha do escritório"
        : "publicação DJEN + inferência pela classe (papel provável, não confirmado)"),
    campo("Data de ajuizamento", p?.data_ajuizamento?.slice(0, 10) ?? "", "DataJud/CNJ"),
    campo("Última movimentação", ultimaMovimentacao(r),
      p?.ultima_movimentacao ? "DataJud/CNJ" : "portal do tribunal"),
    campo("Última publicação (DJEN)", ultimaPublicacao(r), "DJEN/CNJ"),
  ];
}

// Divergência = planilha diz uma coisa, fonte pública diz outra.
// Comparação tolerante (acento/caixa/contém), nunca chute: só marca
// quando os dois lados têm valor e não se reconhecem.
export function divergencias(
  r: RespostaProcesso, linha: LinhaPlanilha,
): string[] {
  const saida: string[] = [];
  const confere = (a: string, b: string) => {
    const [x, y] = [normalizar(a), normalizar(b)];
    return x !== "" && y !== "" && (x.includes(y) || y.includes(x));
  };
  const orgao = r.processo?.orgao_julgador ?? "";
  if (linha.vara && orgao && !confere(linha.vara, orgao)) {
    saida.push(`Vara: planilha "${linha.vara}" ≠ fonte pública "${orgao}"`);
  }
  const comarcaFonte = r.processo?.comarca ?? "";
  if (linha.comarca && comarcaFonte && !confere(linha.comarca, comarcaFonte)) {
    saida.push(`Comarca: planilha "${linha.comarca}" ≠ fonte pública "${comarcaFonte}"`);
  } else if (linha.comarca && !comarcaFonte && orgao && !confere(linha.comarca, orgao)) {
    saida.push(`Comarca "${linha.comarca}" não aparece no órgão da fonte ("${orgao}")`);
  }
  const partes = partesDaPublicacao(r).join(" ");
  if (linha.cliente && partes && !confere(linha.cliente, partes) &&
      !normalizar(partes).includes(normalizar(linha.cliente).split(" ")[0])) {
    saida.push(`Cliente "${linha.cliente}" não aparece entre as partes da publicação`);
  }
  const advogados = advogadosDaPublicacao(r).join(" ");
  if (linha.advogado && advogados && !confere(linha.advogado, advogados)) {
    saida.push(`Advogado: planilha "${linha.advogado}" ≠ publicação "${advogados}"`);
  }
  // Qualificação da planilha × papel provável do cliente no DJEN.
  // Só compara quando o cliente é identificado entre os destinatários
  // da publicação; sem identificação, não se chuta divergência.
  if (linha.qualificacao) {
    const q = normalizarQualificacao(linha.qualificacao);
    if (q.situacao === "revisar") {
      saida.push(`Qualificação da planilha "${q.original}" — revisar (${q.motivos.join("; ")})`);
    } else if (linha.cliente) {
      const cliente = (r.publicacoes ?? []).flatMap((p) => p.destinatarios ?? [])
        .find((d) => d.nome && confere(linha.cliente, d.nome));
      const daPlanilha = familiaDoPapel(q.sugestao);
      const doDJEN = cliente?.papel_provavel
        ? familiaDoPapel(cliente.papel_provavel) : undefined;
      if (cliente && daPlanilha && doDJEN &&
          (daPlanilha.polo !== doDJEN.polo || daPlanilha.familia !== doDJEN.familia)) {
        saida.push(`Qualificação: planilha "${q.sugestao}" ≠ papel provável ` +
          `"${cliente.papel_provavel}" (${cliente.polo ?? "polo não informado"}) ` +
          `na publicação — conferir`);
      } else if (cliente?.revisar) {
        saida.push(`Papel de "${cliente.nome}" na publicação ficou como ` +
          `"${cliente.polo ?? "sem polo"}" — revisar (classe não mapeada)`);
      }
    }
  }
  if (!r.explicacao.valido) {
    saida.push("Número do processo não passou na conferência (dígito verificador)");
  } else if (r.fontes.datajud === "nao_encontrado") {
    saida.push("Não encontrado na base nacional (sigilo, atraso ou número errado)");
  }
  return saida;
}

export function statusConsulta(r: RespostaProcesso): string {
  if (!r.explicacao.valido) return "número inválido";
  if (r.fontes.datajud === "ok") return "encontrado";
  if (r.encontrado) return "encontrado (outra fonte)";
  if (r.fontes.datajud === "nao_encontrado") return "não encontrado na base nacional";
  if (r.fontes.datajud === "sem_consulta_publica") return "sem consulta pública nacional";
  return "erro na consulta";
}

export function resumoExportavel(r: RespostaProcesso) {
  return {
    status: statusConsulta(r),
    ultimaMovimentacao: ultimaMovimentacao(r),
    ultimaPublicacao: ultimaPublicacao(r),
  };
}

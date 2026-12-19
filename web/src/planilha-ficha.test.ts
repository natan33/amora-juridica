import { describe, expect, it } from "vitest";
import { analisarCSV, gerarCSV, mapearLinhas, montarExportacao } from "./planilha";
import { divergencias, mascararDocumento, montarFicha, NAO_INFORMADO } from "./ficha";
import type { RespostaProcesso } from "./api";

// Dados 100% fictícios.
const CSV = [
  "Pasta;Número do Processo;Cliente;ID Cliente;Vara;Comarca;Qualificação;CNPJ;Responsável;Advogado;Advogado Contrário",
  "101;1234567-04.2024.8.05.0001;Empresa Fictícia LTDA;77;1ª Vara Cível;Salvador;Requerente;12.345.678/0001-90;Ana;Dra. Fictícia;Dr. Contrário",
  "102;0000832-35.2018.4.01.3202;Cliente Dois;78;;;;;;;",
].join("\n");

const resposta: RespostaProcesso = {
  explicacao: { valido: true, numero_formatado: "1234567-04.2024.8.05.0001", tribunal: "TJBA" },
  encontrado: true,
  processo: {
    tribunal: "TJBA", grau: "G1", classe: "Procedimento Comum",
    assuntos: ["Indenização"], orgao_julgador: "2ª Vara Cível de Salvador",
    comarca: "Salvador/BA", comarca_origem: "base nacional CNJ",
    total_movimentacoes: 3,
    ultima_movimentacao: { nome: "Conclusão", data_hora: "2026-12-01T10:00:00-03:00" },
    movimentacoes: [],
  },
  publicacoes: [{
    data: "2026-12-10", tipo: "Intimação", orgao: "2ª Vara Cível",
    texto: "Teor completo fictício.",
    destinatarios: [{ nome: "Empresa Fictícia LTDA", polo: "ATIVO",
      advogados: ["Dra. Fictícia — OAB 12345/BA"] }],
  }],
  fontes: { datajud: "ok", djen: "ok" },
  avisos: [],
};

describe("planilha do escritório", () => {
  it("mapeia colunas tolerante a acento e variação", () => {
    const imp = mapearLinhas(analisarCSV(CSV));
    expect(imp.linhas).toHaveLength(2);
    expect(imp.linhas[0]).toMatchObject({
      pasta: "101", cliente: "Empresa Fictícia LTDA", idCliente: "77",
      vara: "1ª Vara Cível", comarca: "Salvador", qualificacao: "Requerente",
      responsavel: "Ana", advogadoContrario: "Dr. Contrário",
    });
    expect(imp.reconhecidas.length).toBe(11);
  });

  it("CSV com vírgula e aspas", () => {
    const linhas = analisarCSV('Pasta,Processo,Cliente\n1,123,"Empresa, LTDA"');
    expect(linhas[1][2]).toBe("Empresa, LTDA");
  });

  it("exportação junta colunas originais + portal e protege fórmula", () => {
    const imp = mapearLinhas(analisarCSV(CSV));
    const linhas = montarExportacao([{
      linha: imp.linhas[0], status: "encontrado",
      ultimaMovimentacao: "Conclusão (2026-12-01)",
      ultimaPublicacao: "2026-12-10 · Intimação",
      divergencias: ["Vara: planilha ≠ fonte"],
    }], imp.colunas);
    expect(linhas[0]).toContain("Portal: última movimentação");
    expect(linhas[1]).toContain("Conclusão (2026-12-01)");
    expect(gerarCSV([["=2+2"]])).toContain('"\'=2+2"');
  });
});

describe("ficha completa", () => {
  it("mostra tudo com origem e não inventa campo sem fonte", () => {
    const imp = mapearLinhas(analisarCSV(CSV));
    const ficha = montarFicha(resposta, imp.linhas[0]);
    const por = Object.fromEntries(ficha.map((c) => [c.rotulo, c]));
    expect(por["Pasta"].valor).toBe("101");
    expect(por["Cliente"].origem).toBe("planilha do escritório");
    expect(por["Vara/Turma (órgão julgador)"].valor).toContain("2ª Vara");
    expect(por["Partes"].valor).toContain("Empresa Fictícia");
    expect(por["CPF/CNPJ"].valor).toBe("12.***.***/****-90");
    const semPlanilha = montarFicha(resposta);
    expect(semPlanilha.find((c) => c.rotulo === "Pasta")?.valor).toBe(NAO_INFORMADO);
    // Comarca vem da fonte pública sem planilha; com planilha, ela manda.
    const comarcaSem = semPlanilha.find((c) => c.rotulo === "Comarca");
    expect(comarcaSem?.valor).toBe("Salvador/BA");
    expect(comarcaSem?.origem).toBe("base nacional CNJ");
    expect(por["Comarca"].valor).toBe("Salvador");
    expect(por["Comarca"].origem).toBe("planilha do escritório");
  });

  it("marca divergência de vara planilha × fonte", () => {
    const imp = mapearLinhas(analisarCSV(CSV));
    const divs = divergencias(resposta, imp.linhas[0]);
    expect(divs.some((d) => d.startsWith("Vara:"))).toBe(true);
    expect(divs.some((d) => d.startsWith("Cliente"))).toBe(false);
  });

  it("mascara CPF", () => {
    expect(mascararDocumento("123.456.789-09")).toBe("***.456.***-09");
  });
});

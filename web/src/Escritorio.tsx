import { useMemo, useRef, useState } from "react";
import { consultarProcesso, type RespostaProcesso } from "./api";
import {
  baixarCSV, baixarXlsx, importarArquivo, montarExportacao,
  type Importacao, type LinhaPlanilha,
} from "./planilha";
import { divergencias, montarFicha, resumoExportavel, statusConsulta } from "./ficha";
import { soDigitos } from "./mascara";

interface Item {
  linha: LinhaPlanilha;
  resposta?: RespostaProcesso;
  erro?: string;
}

// A API aceita 10 consultas/min por IP (protege as fontes públicas):
// a fila anda nesse ritmo, com progresso e botão de parar.
const INTERVALO_MS = 6500;
const espera = (ms: number) => new Promise((r) => setTimeout(r, ms));

export default function Escritorio() {
  const [imp, setImp] = useState<Importacao | null>(null);
  const [itens, setItens] = useState<Item[]>([]);
  const [busca, setBusca] = useState("");
  const [erro, setErro] = useState("");
  const [consultando, setConsultando] = useState(false);
  const [feitos, setFeitos] = useState(0);
  const [selecionado, setSelecionado] = useState<number | null>(null);
  const parar = useRef(false);

  async function aoEscolher(arquivo: File | undefined) {
    if (!arquivo) return;
    setErro("");
    try {
      const importacao = await importarArquivo(arquivo);
      if (!importacao.linhas.length) {
        setErro("A planilha veio vazia ou sem cabeçalho na primeira linha.");
        return;
      }
      if (!importacao.linhas.some((l) => soDigitos(l.numero).length === 20)) {
        setErro("Não achei coluna de número do processo (20 dígitos). " +
          "Confira se o cabeçalho tem algo como \"Número do Processo\" ou \"CNJ\".");
        return;
      }
      setImp(importacao);
      setItens(importacao.linhas.map((linha) => ({ linha })));
      setFeitos(0);
      setSelecionado(null);
    } catch (e) {
      setErro(e instanceof Error ? e.message : "Não conseguimos ler essa planilha.");
    }
  }

  async function consultarFila() {
    parar.current = false;
    setConsultando(true);
    const cache = new Map<string, RespostaProcesso>();
    let concluidos = 0;
    const fila = itens.map((item, i) => ({ item, i }))
      .filter(({ item }) => !item.resposta);
    for (const { item, i } of fila) {
      if (parar.current) break;
      const digitos = soDigitos(item.linha.numero);
      if (digitos.length !== 20) {
        atualizar(i, { erro: "número incompleto na planilha" });
      } else if (cache.has(digitos)) {
        atualizar(i, { resposta: cache.get(digitos) });
      } else {
        try {
          const resposta = await consultarProcesso(item.linha.numero);
          cache.set(digitos, resposta);
          atualizar(i, { resposta });
        } catch (e) {
          atualizar(i, {
            erro: e instanceof Error ? e.message : "erro na consulta",
          });
        }
        if (!parar.current) await espera(INTERVALO_MS);
      }
      concluidos++;
      setFeitos(concluidos);
    }
    setConsultando(false);
  }

  function atualizar(i: number, mudanca: Partial<Item>) {
    setItens((atual) => atual.map((item, j) =>
      j === i ? { ...item, ...mudanca } : item));
  }

  const visiveis = useMemo(() => {
    const termo = busca.toLowerCase();
    return itens.map((item, i) => ({ item, i })).filter(({ item }) =>
      !termo || [item.linha.pasta, item.linha.numero, item.linha.cliente,
        item.linha.vara, item.linha.responsavel]
        .join(" ").toLowerCase().includes(termo));
  }, [itens, busca]);

  function exportar(formato: "csv" | "xlsx") {
    if (!imp) return;
    const linhas = montarExportacao(itens.map((item) => {
      const resumo = item.resposta ? resumoExportavel(item.resposta) : null;
      return {
        linha: item.linha,
        status: item.erro ?? resumo?.status ?? "não consultado",
        ultimaMovimentacao: resumo?.ultimaMovimentacao ?? "",
        ultimaPublicacao: resumo?.ultimaPublicacao ?? "",
        divergencias: item.resposta
          ? divergencias(item.resposta, item.linha) : [],
      };
    }), imp.colunas);
    if (formato === "csv") baixarCSV(linhas);
    else void baixarXlsx(linhas);
  }

  const itemSel = selecionado !== null ? itens[selecionado] : undefined;

  return (
    <section className="cartao" aria-label="Planilha do escritório">
      <h2>Planilha do escritório</h2>
      <p>
        Suba a base em Excel (.xlsx) ou CSV com pasta, número do processo,
        cliente, vara, comarca e o que mais tiver.{" "}
        <strong>A planilha não sai do seu navegador</strong> — só o número
        de cada processo vai à consulta pública, um por vez.
      </p>
      <label htmlFor="planilha">Arquivo da planilha</label>
      <input id="planilha" type="file" accept=".xlsx,.csv"
        onChange={(e) => void aoEscolher(e.target.files?.[0])} />
      {erro && <p role="alert" className="alerta">{erro}</p>}
      {imp && (
        <>
          <p role="status">
            {imp.linhas.length} linha(s) importada(s); colunas reconhecidas:{" "}
            {imp.reconhecidas.join(", ") || "nenhuma"}.
            {imp.truncado && " Importamos as primeiras 500 linhas."}
          </p>
          <label htmlFor="busca-lista">Buscar na lista (pasta, cliente, número…)</label>
          <input id="busca-lista" type="search" value={busca}
            onChange={(e) => setBusca(e.target.value)} />
          {!consultando ? (
            <button type="button" onClick={() => void consultarFila()}>
              Consultar todos ({itens.filter((i) => !i.resposta).length} pendentes)
            </button>
          ) : (
            <>
              <p role="status">
                Consultando {feitos} de {itens.length}… um por vez, no ritmo
                que a base pública aceita. Pode deixar a aba aberta.
              </p>
              <progress value={feitos} max={itens.length} aria-label="Progresso da consulta" />
              <button type="button" className="secundario"
                onClick={() => { parar.current = true; }}>
                Parar a fila
              </button>
            </>
          )}
          <div className="tabela-rolavel">
            <table>
              <thead>
                <tr>
                  <th>Pasta</th><th>Processo</th><th>Cliente</th>
                  <th>Status</th><th>Última movimentação</th><th>Divergências</th>
                </tr>
              </thead>
              <tbody>
                {visiveis.map(({ item, i }) => {
                  const divs = item.resposta
                    ? divergencias(item.resposta, item.linha) : [];
                  return (
                    <tr key={i}>
                      <td>{item.linha.pasta || "—"}</td>
                      <td>
                        <button type="button" className="link-botao"
                          onClick={() => setSelecionado(i)}>
                          {item.linha.numero || "(sem número)"}
                        </button>
                      </td>
                      <td>{item.linha.cliente || "—"}</td>
                      <td>{item.erro ?? (item.resposta
                        ? statusConsulta(item.resposta) : "aguardando")}</td>
                      <td>{item.resposta
                        ? resumoExportavel(item.resposta).ultimaMovimentacao || "—"
                        : "—"}</td>
                      <td>{divs.length ? `⚠ ${divs.length}` : "—"}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <button type="button" className="secundario" onClick={() => exportar("xlsx")}>
            Exportar resultado em Excel (.xlsx)
          </button>
          <button type="button" className="secundario" onClick={() => exportar("csv")}>
            Exportar resultado em CSV
          </button>
        </>
      )}
      {itemSel?.resposta && (
        <div aria-label="Ficha do processo selecionado">
          <h3>Ficha completa — pasta {itemSel.linha.pasta || "—"}</h3>
          <dl>
            {montarFicha(itemSel.resposta, itemSel.linha).map((campo) => (
              <div key={campo.rotulo} className="campo-ficha">
                <dt>{campo.rotulo}</dt>
                <dd>{campo.valor} <span className="origem">({campo.origem})</span></dd>
              </div>
            ))}
          </dl>
          {divergencias(itemSel.resposta, itemSel.linha).length > 0 && (
            <>
              <h4>Divergências para conferir</h4>
              <ul>
                {divergencias(itemSel.resposta, itemSel.linha).map((d) => (
                  <li key={d}>{d}</li>
                ))}
              </ul>
            </>
          )}
        </div>
      )}
    </section>
  );
}

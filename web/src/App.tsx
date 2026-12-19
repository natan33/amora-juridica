import { useRef, useState } from "react";
import { consultarProcesso, type RespostaProcesso } from "./api";
import { completo, mascarar, soDigitos } from "./mascara";
import Escritorio from "./Escritorio";
import { montarFicha } from "./ficha";

// Tradução simples dos andamentos mais comuns. É explicação geral,
// não interpretação do caso da pessoa.
const SIGNIFICADOS: [RegExp, string][] = [
  [/\b(sentença|sentenca|julgamento|acórdão|acordao)\b/i, "Houve uma decisão importante do juiz. Leia o teor no site do tribunal ou fale com seu advogado."],
  [/\bdistribui/i, "O processo entrou no tribunal e foi encaminhado para uma vara."],
  [/\bconclus/i, "O processo foi enviado para o juiz decidir ou despachar."],
  [/\bjuntada\b/i, "Um documento ou petição foi anexado ao processo."],
  [/\bintima/i, "Alguém do processo foi avisado oficialmente de um ato ou prazo."],
  [/\bcitação\b|\bcitacao\b/i, "A outra parte foi chamada oficialmente para o processo."],
  [/\bdespacho\b/i, "O juiz deu uma ordem ou andamento simples no processo."],
  [/\b(audiência|audiencia)\b/i, "Foi marcada ou aconteceu uma audiência."],
  [/\b(expedição|expedicao|mandado)\b/i, "O cartório emitiu um documento para cumprir alguma ordem."],
  [/\barquiv/i, "O processo foi guardado/encerrado na secretaria."],
  [/\bbaixa\b/i, "O processo foi encerrado ou enviado para outro lugar."],
  [/\b(recurso|apelação|apelacao)\b/i, "Alguém pediu revisão da decisão em instância superior."],
];

function significado(nome: string): string | undefined {
  return SIGNIFICADOS.find(([padrao]) => padrao.test(nome))?.[1];
}

function dataSimples(iso?: string): string {
  if (!iso) return "data não informada";
  // Data sem hora de verdade é tratada como data (sem deslocar o dia
  // por fuso): lê ano/mês/dia direto do texto ISO.
  const m = iso.match(/^(\d{4})-(\d{2})-(\d{2})(?:T(\d{2}):(\d{2}))?/);
  if (!m) return "data não informada";
  const meses = ["janeiro","fevereiro","março","abril","maio","junho",
    "julho","agosto","setembro","outubro","novembro","dezembro"];
  const base = `${Number(m[3])} de ${meses[Number(m[2]) - 1]} de ${m[1]}`;
  const hora = m[4] && !(m[4] === "00" && m[5] === "00")
    ? `, às ${m[4]}h${m[5]}` : "";
  return base + hora;
}

type Estado =
  | { tipo: "inicio" }
  | { tipo: "buscando" }
  | { tipo: "erro"; mensagem: string }
  | { tipo: "resultado"; resposta: RespostaProcesso };

export default function App() {
  const [numero, setNumero] = useState("");
  const [estado, setEstado] = useState<Estado>({ tipo: "inicio" });
  const resultadoRef = useRef<HTMLDivElement>(null);
  const digitos = soDigitos(numero).length;
  const podeBuscar = completo(numero) && estado.tipo !== "buscando";

  async function buscar(evento: React.FormEvent) {
    evento.preventDefault();
    if (estado.tipo === "buscando") return;
    if (!completo(numero)) {
      setEstado({
        tipo: "erro",
        mensagem: `Faltam números: você digitou ${digitos} de 20 dígitos. Confira o número completo do processo.`,
      });
      return;
    }
    setEstado({ tipo: "buscando" });
    try {
      const resposta = await consultarProcesso(numero);
      setEstado({ tipo: "resultado", resposta });
      requestAnimationFrame(() =>
        resultadoRef.current?.focus({ preventScroll: false }),
      );
    } catch (e) {
      setEstado({
        tipo: "erro",
        mensagem:
          e instanceof Error
            ? e.message
            : "Não conseguimos consultar agora. Tente de novo em alguns minutos.",
      });
    }
  }

  return (
    <main className="pagina">
      <header>
        <h1>Consultar processo</h1>
        <p className="subtitulo">
          Digite o número do processo e veja o andamento em linguagem simples.
          É gratuito e não precisa de cadastro.
        </p>
      </header>

      <form onSubmit={buscar} noValidate>
        <label htmlFor="numero">Número do processo</label>
        <p id="ajuda" className="ajuda">
          São 20 números, assim: 0000000-00.0000.0.00.0000. Pode colar com
          ou sem os pontos.
        </p>
        <input
          id="numero"
          name="numero"
          type="text"
          inputMode="numeric"
          autoComplete="off"
          maxLength={25}
          aria-describedby="ajuda contador"
          aria-invalid={estado.tipo === "erro"}
          placeholder="0000000-00.0000.0.00.0000"
          value={numero}
          onChange={(e) => {
            setNumero(mascarar(e.target.value));
            if (estado.tipo === "resultado" || estado.tipo === "erro") {
              setEstado({ tipo: "inicio" });
            }
          }}
        />
        <p id="contador" className="contador">
          {digitos === 20
            ? "Número completo. Agora toque em Consultar."
            : `${digitos} de 20 números digitados`}
        </p>
        <button type="submit" disabled={!podeBuscar}>
          {estado.tipo === "buscando" ? "Consultando…" : "Consultar"}
        </button>
      </form>

      <div ref={resultadoRef} tabIndex={-1} className="resultado">
        {estado.tipo === "buscando" && (
          <p role="status" className="cartao">
            Consultando a base nacional, pode demorar um pouco (até um
            minuto). Não feche esta tela…
          </p>
        )}
        {estado.tipo === "erro" && (
          <p role="alert" className="cartao erro">
            {estado.mensagem}
          </p>
        )}
        {estado.tipo === "resultado" && <Resultado resposta={estado.resposta} />}
      </div>

      <Escritorio />

      <footer>
        <p>
          Consulta pública e gratuita, com dados da base nacional do CNJ
          (DataJud), das publicações do Diário de Justiça Eletrônico
          Nacional (DJEN) e, para a Bahia, da consulta pública do TJBA/PJe. A base
          nacional pode estar atrasada em relação ao site do tribunal.
        </p>
        <p>
          <strong>Isto não é aconselhamento jurídico.</strong> Para entender o
          que fazer no seu caso, fale com um advogado ou com a Defensoria
          Pública.
        </p>
      </footer>
    </main>
  );
}

function Resultado({ resposta }: { resposta: RespostaProcesso }) {
  const { explicacao, processo, tjba, rpa, publicacoes } = resposta;
  const [mostrarTodas, setMostrarTodas] = useState(false);
  const visiveis = processo
    ? (mostrarTodas ? processo.movimentacoes : processo.movimentacoes.slice(0, 50))
    : [];
  return (
    <section aria-label="Resultado da consulta">
      <div className="cartao">
        <h2>{explicacao.numero_formatado}</h2>
        {explicacao.resumo && <p>{explicacao.resumo}</p>}
        {!explicacao.valido && (
          <p role="alert" className="alerta">
            Esse número não passou na conferência: provavelmente algum dígito
            foi digitado errado. Confira no documento e tente de novo.
          </p>
        )}
        {explicacao.valido && resposta.fontes.datajud === "erro" && !processo && (
          <p className="alerta" role="alert">
            Não conseguimos consultar a base nacional agora — isso é falha
            nossa ou da base, não quer dizer que o processo não existe.
            Tente de novo em alguns minutos.
          </p>
        )}
        {explicacao.valido && resposta.fontes.datajud === "nao_encontrado" && !resposta.encontrado && (
          <p className="alerta">
            Não encontramos o andamento desse processo na base nacional agora.
            Isso não quer dizer que ele não existe: pode estar em sigilo
            (processo sigiloso não aparece em consulta pública), ainda não ter
            sido enviado pelo tribunal ou a base estar atrasada. Para
            confirmar, consulte no site oficial do tribunal indicado acima
            ou fale com o advogado do caso.
          </p>
        )}
        {explicacao.valido && resposta.fontes.datajud === "sem_consulta_publica" && (
          <p className="alerta">
            O tribunal deste número não está na base nacional de consulta
            pública, então não conseguimos buscar o andamento por aqui. Isso
            não quer dizer que o processo não existe: consulte direto no
            site oficial do tribunal indicado acima, na área de consulta
            processual pública.
          </p>
        )}
      </div>

      {processo && (
        <div className="cartao">
          <h3>Resumo do processo</h3>
          <dl>
            {processo.classe && (<><dt>Tipo de processo</dt><dd>{processo.classe}</dd></>)}
            {processo.assuntos?.length ? (<><dt>Assunto</dt><dd>{processo.assuntos.join(", ")}</dd></>) : null}
            {processo.orgao_julgador && (<><dt>Onde está</dt><dd>{processo.orgao_julgador}</dd></>)}
            {processo.data_ajuizamento && (<><dt>Começou em</dt><dd>{dataSimples(processo.data_ajuizamento)}</dd></>)}
            <dt>Movimentações</dt>
            <dd>{processo.total_movimentacoes} no total</dd>
            {processo.ultima_atualizacao_base && (<><dt>Base atualizada em</dt><dd>{dataSimples(processo.ultima_atualizacao_base)}</dd></>)}
          </dl>
          {processo.ultima_movimentacao && (
            <p className="ultima">
              <strong>Última movimentação:</strong>{" "}
              {processo.ultima_movimentacao.nome} —{" "}
              {dataSimples(processo.ultima_movimentacao.data_hora)}
            </p>
          )}
        </div>
      )}

      {explicacao.valido && (
        <div className="cartao">
          <h3>Ficha completa do processo</h3>
          <p>Tudo que a fonte pública informa, com a origem de cada campo.
          Campo sem fonte aparece como "não informado" — não inventamos dado.</p>
          <dl>
            {montarFicha(resposta).map((campo) => (
              <div key={campo.rotulo} className="campo-ficha">
                <dt>{campo.rotulo}</dt>
                <dd>{campo.valor} <span className="origem">({campo.origem})</span></dd>
              </div>
            ))}
          </dl>
        </div>
      )}

      {processo && processo.movimentacoes.length > 0 && (
        <div className="cartao">
          <h3>Andamento, do mais recente para o mais antigo</h3>
          <ol className="linha-do-tempo">
            {visiveis.map((mov, i) => (
              <li key={`${mov.data_hora}-${i}`}>
                <time>{dataSimples(mov.data_hora)}</time>
                <strong>{mov.nome}</strong>
                {significado(mov.nome) && <span>{significado(mov.nome)}</span>}
              </li>
            ))}
          </ol>
          {!mostrarTodas && processo.movimentacoes.length > 50 && (
            <button type="button" className="secundario"
              onClick={() => setMostrarTodas(true)}>
              Mostrar todas as {processo.movimentacoes.length} movimentações
            </button>
          )}
        </div>
      )}
      {processo && processo.movimentacoes.length === 0 && (
        <div className="cartao">
          <p>Encontramos o processo, mas a base nacional ainda não traz
          movimentações dele.</p>
        </div>
      )}

      {tjba && tjba.status === "ok" && tjba.movimentacoes?.length ? (
        <div className="cartao">
          <h3>Direto do site do TJBA (Bahia)</h3>
          <p>
            Última movimentação no portal do tribunal:{" "}
            <strong>{tjba.ultima_movimentacao?.nome}</strong> —{" "}
            {dataSimples(tjba.ultima_movimentacao?.data_hora)}
          </p>
        </div>
      ) : null}
      {tjba && tjba.status === "bloqueado_captcha" && (
        <div className="cartao">
          <h3>Site do TJBA</h3>
          <p>
            O portal do tribunal pediu uma verificação anti-robô, então não
            conseguimos ler direto de lá. Você pode consultar manualmente:{" "}
            <a href={tjba.url_consulta} target="_blank" rel="noreferrer">
              consulta pública do TJBA (abre em outra aba)
            </a>
            .
          </p>
        </div>
      )}

      {explicacao.valido && resposta.fontes.tjba === "fora_de_escopo" && (
        <div className="cartao">
          <h3>Consulta direta no portal do tribunal</h3>
          <p>
            Este processo não é da Bahia, então a consulta direta no portal
            do TJBA não se aplica a ele. A base nacional (DataJud/CNJ) cobre
            tribunais de todo o Brasil e foi ela que consultamos aqui.
          </p>
        </div>
      )}
      {rpa && rpa.status === "ok" && rpa.movimentacoes?.length ? (
        <div className="cartao">
          <h3>Direto do portal do tribunal (via robô de consulta)</h3>
          <p>
            Última movimentação no portal:{" "}
            <strong>{rpa.ultima_movimentacao?.nome}</strong> —{" "}
            {dataSimples(rpa.ultima_movimentacao?.data_hora)}
          </p>
        </div>
      ) : null}
      {rpa && rpa.status === "bloqueado_captcha" && (
        <div className="cartao">
          <h3>Portal do tribunal</h3>
          <p>
            O portal pediu uma verificação anti-robô, então nosso robô de
            consulta parou — ele não tenta passar por captcha. Você pode
            consultar manualmente:{" "}
            <a href={rpa.url_consulta} target="_blank" rel="noreferrer">
              consulta pública oficial (abre em outra aba)
            </a>
            .
          </p>
        </div>
      )}

      {explicacao.valido && (
        <div className="cartao">
          <h3>Publicações no Diário de Justiça (DJEN)</h3>
          {publicacoes && publicacoes.length > 0 ? (
            <>
              <p>
                Achamos {publicacoes.length} publicação(ões) deste processo
                no diário oficial nacional. É de publicação que costuma sair
                prazo — mas isto <strong>não é confirmação de leitura</strong>:
                confira no diário oficial e com o advogado do caso.
              </p>
              <ol className="linha-do-tempo">
                {publicacoes.map((pub, i) => (
                  <li key={`${pub.data}-${i}`}>
                    <time>{dataSimples(pub.data)}</time>
                    <strong>
                      {[pub.tipo, pub.tribunal, pub.orgao].filter(Boolean).join(" · ") || "Publicação"}
                    </strong>
                    {pub.destinatarios?.length ? (
                      <span>
                        Partes/advogados na publicação:{" "}
                        {pub.destinatarios.map((d) => {
                          const parte = d.nome
                            ? `${d.nome}${d.polo ? ` (${d.polo}` : ""}` +
                              `${d.papel_provavel ? ` — papel provável: ${d.papel_provavel}` : d.polo ? " — papel não inferido, revisar" : ""}` +
                              `${d.polo ? ")" : ""}`
                            : "";
                          return [parte, ...(d.advogados ?? [])]
                            .filter(Boolean).join(" · ");
                        }).join(" | ")}
                        {pub.destinatarios.some((d) => d.papel_provavel) && (
                          <small>
                            {" "}Papel provável = publicação DJEN + inferência
                            pela classe do processo; não é confirmado.
                            Terceiro interessado, quando existe, aparece no
                            polo ativo.
                          </small>
                        )}
                      </span>
                    ) : null}
                    {pub.texto ? (
                      <details>
                        <summary>Ler a publicação inteira</summary>
                        <p className="teor">{pub.texto}</p>
                        <button type="button" className="secundario"
                          onClick={() => void navigator.clipboard?.writeText(pub.texto ?? "")}>
                          Copiar publicação
                        </button>
                      </details>
                    ) : pub.trecho && <span>{pub.trecho}</span>}
                    {pub.link && (
                      <span>
                        <a href={pub.link} target="_blank" rel="noreferrer">
                          Ver no diário oficial (abre em outra aba)
                        </a>
                      </span>
                    )}
                  </li>
                ))}
              </ol>
            </>
          ) : resposta.fontes.djen === "erro" ? (
            <p>
              Não conseguimos consultar o Diário de Justiça agora. Tente de
              novo em alguns minutos — isso não quer dizer que não há
              publicação.
            </p>
          ) : (
            <p>
              Nenhuma publicação deste processo foi encontrada no Diário de
              Justiça Eletrônico Nacional. Isso pode acontecer se ainda não
              houve intimação por diário ou se o processo está em sigilo.
            </p>
          )}
        </div>
      )}

      <div className="cartao avisos">
        <h3>Importante saber</h3>
        <ul>
          {resposta.avisos.map((aviso, i) => (
            <li key={i}>{aviso}</li>
          ))}
          {resposta.comparacao?.diferenca_dias !== undefined &&
            resposta.comparacao.diferenca_dias > 0 && (
              <li>
                O site do tribunal está {resposta.comparacao.diferenca_dias}{" "}
                dia(s) à frente da base nacional neste processo.
              </li>
            )}
          {resposta.consultado_em && (
            <li>Consulta feita em {dataSimples(resposta.consultado_em)}.</li>
          )}
        </ul>
        <button type="button" className="secundario" onClick={() => window.print()}>
          Imprimir ou salvar esta consulta
        </button>
      </div>
    </section>
  );
}

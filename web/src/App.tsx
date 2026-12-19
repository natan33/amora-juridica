import { useRef, useState } from "react";
import { consultarProcesso, type RespostaProcesso } from "./api";
import { completo, mascarar, soDigitos } from "./mascara";

// Tradução simples dos andamentos mais comuns. É explicação geral,
// não interpretação do caso da pessoa.
const SIGNIFICADOS: [RegExp, string][] = [
  [/distribui/i, "O processo entrou no tribunal e foi encaminhado para uma vara."],
  [/conclus/i, "O processo foi enviado para o juiz decidir ou despachar."],
  [/juntada/i, "Um documento ou petição foi anexado ao processo."],
  [/intima/i, "Alguém do processo foi avisado oficialmente de um ato ou prazo."],
  [/cita/i, "A outra parte foi chamada oficialmente para o processo."],
  [/sentença|sentenca|julgamento/i, "Houve uma decisão importante do juiz. Leia o teor no site do tribunal ou fale com seu advogado."],
  [/despacho/i, "O juiz deu uma ordem ou andamento simples no processo."],
  [/audiência|audiencia/i, "Foi marcada ou aconteceu uma audiência."],
  [/expedição|expedicao|mandado/i, "O cartório emitiu um documento para cumprir alguma ordem."],
  [/arquiv/i, "O processo foi guardado/encerrado na secretaria."],
  [/baixa/i, "O processo foi encerrado ou enviado para outro lugar."],
  [/recurso|apelação|apelacao/i, "Alguém pediu revisão da decisão em instância superior."],
];

function significado(nome: string): string | undefined {
  return SIGNIFICADOS.find(([padrao]) => padrao.test(nome))?.[1];
}

function dataSimples(iso?: string): string {
  if (!iso) return "data não informada";
  const data = new Date(iso);
  if (Number.isNaN(data.getTime())) return iso;
  return data.toLocaleDateString("pt-BR", {
    day: "2-digit", month: "long", year: "numeric",
  });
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
          aria-describedby="ajuda contador"
          placeholder="0000000-00.0000.0.00.0000"
          value={numero}
          onChange={(e) => setNumero(mascarar(e.target.value))}
        />
        <p id="contador" className="contador" aria-live="polite">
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
            Estamos consultando a base pública nacional. Pode levar alguns
            segundos…
          </p>
        )}
        {estado.tipo === "erro" && (
          <p role="alert" className="cartao erro">
            {estado.mensagem}
          </p>
        )}
        {estado.tipo === "resultado" && <Resultado resposta={estado.resposta} />}
      </div>

      <footer>
        <p>
          Consulta pública e gratuita, com dados da base nacional do CNJ
          (DataJud) e, para a Bahia, da consulta pública do TJBA/PJe. A base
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
  const { explicacao, processo, tjba } = resposta;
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
        {explicacao.valido && !resposta.encontrado && (
          <p className="alerta">
            Não encontramos o andamento desse processo na base nacional agora.
            Isso não quer dizer que ele não existe: pode estar em sigilo, ainda
            não ter sido enviado pelo tribunal ou a base estar atrasada.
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

      {processo && processo.movimentacoes.length > 0 && (
        <div className="cartao">
          <h3>Andamento, do mais recente para o mais antigo</h3>
          <ol className="linha-do-tempo">
            {processo.movimentacoes.map((mov, i) => (
              <li key={`${mov.data_hora}-${i}`}>
                <time>{dataSimples(mov.data_hora)}</time>
                <strong>{mov.nome}</strong>
                {significado(mov.nome) && <span>{significado(mov.nome)}</span>}
              </li>
            ))}
          </ol>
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
              consulta pública do TJBA
            </a>
            .
          </p>
        </div>
      )}

      <div className="cartao avisos">
        <h3>Importante saber</h3>
        <ul>
          {resposta.avisos.map((aviso) => (
            <li key={aviso}>{aviso}</li>
          ))}
        </ul>
        <button type="button" className="secundario" onClick={() => window.print()}>
          Imprimir ou salvar esta consulta
        </button>
      </div>
    </section>
  );
}

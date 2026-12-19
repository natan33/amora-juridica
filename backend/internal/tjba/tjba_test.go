package tjba

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Número fictício com dígito verificador válido (TJBA: 8.05).
const numeroFicticio = "1234567-04.2024.8.05.0001"

const paginaFormulario = `<html><body>
<form id="fPP" name="fPP" method="post"
      action="/pje/ConsultaPublica/listView.seam">
  <input type="hidden" name="fPP" value="fPP" />
  <input type="text" name="fPP:numeroProcesso:numeroSequencial" />
  <input type="text" name="fPP:numeroProcesso:digitoVerificador" />
  <input type="text" name="fPP:numeroProcesso:ano" />
  <input type="text" name="fPP:numeroProcesso:ramoJustica" />
  <input type="text" name="fPP:numeroProcesso:tribunal" />
  <input type="text" name="fPP:numeroProcesso:origem" />
  <input type="submit" name="fPP:searchProcessos" value="Pesquisar" />
  <input type="hidden" name="javax.faces.ViewState" value="estado-ficticio" />
</form></body></html>`

const paginaResultados = `<html><body><table>
<tr><td>1234567-04.2024.8.05.0001</td>
<td><a href="/pje/ConsultaPublica/Detalhe/listView.seam?idProcesso=999">
Detalhe do processo</a></td></tr>
</table></body></html>`

// Detalhe fictício: inclui "partes" para provar que nada além de
// data/hora + nome da movimentação sai do parser.
const paginaDetalhe = `<html><body>
<table><tr><td>Polo ativo</td><td>FULANO FICTÍCIO</td></tr>
<tr><td>Polo passivo</td><td>EMPRESA FICTÍCIA LTDA</td></tr></table>
<table>
<tr><th>Data</th><th>Movimentação</th></tr>
<tr><td>10/03/2026 09:15:00</td><td>Conclusão</td></tr>
<tr><td>02/01/2026 14:00:00</td><td>Distribuído por sorteio</td></tr>
<tr><td>10/03/2026 09:15:00</td><td>Conclusão</td></tr>
<tr><td>20/05/2026</td><td>Recebidos os autos</td></tr>
</table></body></html>`

func servidorFake(t *testing.T, captcha bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.Contains(r.URL.Path, "Detalhe"):
				fmt.Fprint(w, paginaDetalhe)
			case r.Method == http.MethodPost:
				if err := r.ParseForm(); err != nil {
					t.Errorf("ParseForm: %v", err)
				}
				esperado := map[string]string{
					"fPP:numeroProcesso:numeroSequencial":  "1234567",
					"fPP:numeroProcesso:digitoVerificador": "04",
					"fPP:numeroProcesso:ano":               "2024",
					"fPP:numeroProcesso:ramoJustica":       "8",
					"fPP:numeroProcesso:tribunal":          "05",
					"fPP:numeroProcesso:origem":            "0001",
					"javax.faces.ViewState":                "estado-ficticio",
				}
				for campo, valor := range esperado {
					if got := r.Form.Get(campo); got != valor {
						t.Errorf("campo %s = %q, esperado %q",
							campo, got, valor)
					}
				}
				fmt.Fprint(w, paginaResultados)
			default:
				if captcha {
					fmt.Fprint(w, paginaFormulario+
						`<div class="captcha">Deslize para confirmar</div>`)
					return
				}
				fmt.Fprint(w, paginaFormulario)
			}
		}))
}

func TestConsultarFluxoCompleto(t *testing.T) {
	servidor := servidorFake(t, false)
	defer servidor.Close()
	cliente := Novo(Opcoes{URLBase: servidor.URL + "/pje/ConsultaPublica/listView.seam"})

	r := cliente.Consultar(context.Background(), numeroFicticio)
	if !r.OK || r.Status != StatusOK {
		t.Fatalf("esperado ok, veio %+v", r)
	}
	if r.TotalMovimentacoes != 3 {
		t.Fatalf("total = %d, esperado 3 (deduplicado)", r.TotalMovimentacoes)
	}
	// Ordem cronológica e última correta.
	if r.Movimentacoes[0].Nome != "Distribuído por sorteio" {
		t.Errorf("primeira = %q", r.Movimentacoes[0].Nome)
	}
	if r.UltimaMovimentacao == nil ||
		r.UltimaMovimentacao.Nome != "Recebidos os autos" ||
		r.UltimaMovimentacao.DataHora != "2026-05-20T00:00:00-03:00" {
		t.Errorf("última = %+v", r.UltimaMovimentacao)
	}
	// Partes nunca vazam para o resultado.
	for _, mov := range r.Movimentacoes {
		if strings.Contains(mov.Nome, "FICTÍC") {
			t.Errorf("parte vazou na movimentação: %q", mov.Nome)
		}
	}
}

func TestConsultarCaptchaBloqueiaSemBypass(t *testing.T) {
	servidor := servidorFake(t, true)
	defer servidor.Close()
	cliente := Novo(Opcoes{URLBase: servidor.URL + "/pje/ConsultaPublica/listView.seam"})

	r := cliente.Consultar(context.Background(), numeroFicticio)
	if r.OK || r.Status != StatusBloqueadoCaptcha {
		t.Fatalf("esperado bloqueado_captcha, veio %+v", r)
	}
	if !strings.Contains(r.Erro, "não tenta passar por captcha") {
		t.Errorf("erro deveria explicar o bloqueio: %q", r.Erro)
	}
}

func TestConsultarForaDeEscopoNaoChamaRede(t *testing.T) {
	cliente := Novo(Opcoes{URLBase: "http://127.0.0.1:1/inexistente"})
	// Exemplo público TRF1 da documentação oficial.
	r := cliente.Consultar(context.Background(), "0000832-35.2018.4.01.3202")
	if r.Status != StatusForaDeEscopo {
		t.Fatalf("esperado fora_de_escopo, veio %+v", r)
	}
}

func TestConsultarNaoEncontrado(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				fmt.Fprint(w, `<html><body>Nenhum resultado `+
					`encontrado.</body></html>`)
				return
			}
			fmt.Fprint(w, paginaFormulario)
		}))
	defer servidor.Close()
	cliente := Novo(Opcoes{URLBase: servidor.URL + "/pje/ConsultaPublica/listView.seam"})

	r := cliente.Consultar(context.Background(), numeroFicticio)
	if r.OK || r.Status != StatusNaoEncontrado {
		t.Fatalf("esperado nao_encontrado, veio %+v", r)
	}
}

func TestExtrairMovimentacoesIgnoraLinhasSemData(t *testing.T) {
	movs := ExtrairMovimentacoes(paginaDetalhe)
	if len(movs) != 3 {
		t.Fatalf("extraiu %d, esperado 3: %+v", len(movs), movs)
	}
}

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"portal-processos/backend/internal/datajud"
	"portal-processos/backend/internal/tjba"
)

// Número público de exemplo da documentação oficial; dados fictícios.
const numeroExemplo = "0000832-35.2018.4.01.3202"

const respostaDataJud = `{"hits":{"total":{"value":1},"hits":[{"_source":{
  "numeroProcesso":"00008323520184013202","tribunal":"TRF1","grau":"G1",
  "classe":{"codigo":7,"nome":"Procedimento Comum Cível"},
  "assuntos":[{"codigo":1,"nome":"Assunto fictício"}],
  "orgaoJulgador":{"codigo":3202,"nome":"Vara fictícia"},
  "dataAjuizamento":"20181029000000","nivelSigilo":0,
  "movimentos":[
    {"codigo":26,"nome":"Distribuição","dataHora":"2018-10-29T00:00:00.000Z"},
    {"codigo":51,"nome":"Conclusão","dataHora":"2026-11-20T00:00:00.000Z"}]
}}]}}`

func servidorTeste(transporte datajud.Transporte) *Servidor {
	return &Servidor{
		DataJud: datajud.Novo(datajud.Opcoes{
			APIKey: "chave-de-teste", Transporte: transporte, SemWiki: true}),
		TJBA: tjba.Novo(tjba.Opcoes{URLBase: "http://127.0.0.1:1/"}),
	}
}

func chamar(t *testing.T, s *Servidor, alvo string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, alvo, nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("resposta não é JSON: %s", rec.Body.String())
	}
	return rec.Code, corpo
}

func TestValidarOffline(t *testing.T) {
	s := servidorTeste(nil)
	status, corpo := chamar(t, s, "/api/validar?numero="+numeroExemplo)
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	validacao := corpo["validacao"].(map[string]any)
	if validacao["valido"] != true || validacao["alias_datajud"] != "trf1" {
		t.Errorf("validação inesperada: %v", validacao)
	}
}

func TestProcessoEncontradoSimplificado(t *testing.T) {
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		return 200, respostaDataJud, nil
	})
	status, corpo := chamar(t, s, "/api/processo?numero="+numeroExemplo)
	if status != http.StatusOK || corpo["encontrado"] != true {
		t.Fatalf("status %d corpo %v", status, corpo)
	}
	processo := corpo["processo"].(map[string]any)
	if processo["classe"] != "Procedimento Comum Cível" ||
		processo["orgao_julgador"] != "Vara fictícia" {
		t.Errorf("capa inesperada: %v", processo)
	}
	movs := processo["movimentacoes"].([]any)
	if len(movs) != 2 || movs[0].(map[string]any)["nome"] != "Conclusão" {
		t.Errorf("movimentações deveriam vir da mais recente: %v", movs)
	}
	avisos := strings.Join(func() []string {
		var out []string
		for _, a := range corpo["avisos"].([]any) {
			out = append(out, a.(string))
		}
		return out
	}(), " ")
	if !strings.Contains(avisos, "Não é aconselhamento jurídico") ||
		!strings.Contains(avisos, "atrasada") {
		t.Errorf("avisos obrigatórios ausentes: %s", avisos)
	}
}

func TestProcessoFonteForaDoArDegrada(t *testing.T) {
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		return 0, "", context.DeadlineExceeded
	})
	status, corpo := chamar(t, s, "/api/processo?numero="+numeroExemplo)
	if status != http.StatusOK || corpo["encontrado"] != false {
		t.Fatalf("deveria degradar com 200: %d %v", status, corpo)
	}
	if corpo["fontes"].(map[string]any)["datajud"] != "erro" {
		t.Errorf("fonte deveria ser erro: %v", corpo["fontes"])
	}
	if corpo["explicacao"].(map[string]any)["valido"] != true {
		t.Errorf("explicação offline deveria funcionar: %v", corpo["explicacao"])
	}
}

func TestNumeroMalFormadoEDigitoErrado(t *testing.T) {
	chamou := false
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		chamou = true
		return 200, respostaDataJud, nil
	})
	status, _ := chamar(t, s, "/api/processo?numero=123")
	if status != http.StatusBadRequest {
		t.Errorf("mal formado deveria ser 400, foi %d", status)
	}
	// Mesmo número com dígito verificador trocado: explica, não consulta.
	status, corpo := chamar(t, s, "/api/processo?numero=0000832-36.2018.4.01.3202")
	if status != http.StatusOK || corpo["encontrado"] != false {
		t.Errorf("dígito errado: %d %v", status, corpo)
	}
	if chamou {
		t.Error("não deveria chamar a fonte com número inválido")
	}
}

func TestRateLimit(t *testing.T) {
	s := servidorTeste(nil)
	s.LimitePorMinuto = 2
	for i := 0; i < 2; i++ {
		if status, _ := chamar(t, s, "/api/validar?numero="+numeroExemplo); status != 200 {
			t.Fatalf("chamada %d: %d", i, status)
		}
	}
	if status, _ := chamar(t, s, "/api/validar?numero="+numeroExemplo); status != 429 {
		t.Errorf("terceira chamada deveria ser 429, foi %d", status)
	}
	if status, _ := chamar(t, s, "/api/saude"); status != 200 {
		t.Errorf("saúde não entra no limite: %d", status)
	}
}

func TestProcessoSigilosoNaoExibe(t *testing.T) {
	resposta := strings.Replace(respostaDataJud, `"nivelSigilo":0`, `"nivelSigilo":1`, 1)
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		return 200, resposta, nil
	})
	_, corpo := chamar(t, s, "/api/processo?numero="+numeroExemplo)
	if corpo["encontrado"] != false || corpo["processo"] != nil {
		t.Errorf("sigiloso não pode ser exibido: %v", corpo)
	}
}

func TestProcessoDeOutroNumeroNaoExibe(t *testing.T) {
	resposta := strings.Replace(respostaDataJud,
		`"numeroProcesso":"00008323520184013202"`,
		`"numeroProcesso":"00008323520184013203"`, 1)
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		return 200, resposta, nil
	})
	_, corpo := chamar(t, s, "/api/processo?numero="+numeroExemplo)
	if corpo["encontrado"] != false || corpo["processo"] != nil {
		t.Errorf("hit de outro número não pode ser exibido: %v", corpo)
	}
}

func avisosTexto(corpo map[string]any) string {
	var out []string
	for _, a := range corpo["avisos"].([]any) {
		out = append(out, a.(string))
	}
	return strings.Join(out, " ")
}

func TestMensagemForaDaBahiaExplicaBaseNacional(t *testing.T) {
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		return 200, respostaDataJud, nil
	})
	_, corpo := chamar(t, s, "/api/processo?numero="+numeroExemplo)
	avisos := avisosTexto(corpo)
	if !strings.Contains(avisos, "não é da Bahia") ||
		!strings.Contains(avisos, "todo o Brasil") {
		t.Errorf("mensagem de fora de cobertura ausente: %s", avisos)
	}
}

func TestMensagemNaoEncontradoExplicaSigiloEOndeConsultar(t *testing.T) {
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		return 200, `{"hits":{"total":{"value":0},"hits":[]}}`, nil
	})
	_, corpo := chamar(t, s, "/api/processo?numero="+numeroExemplo)
	avisos := avisosTexto(corpo)
	for _, trecho := range []string{"não quer dizer que ele não existe",
		"sigilo", "site oficial do tribunal"} {
		if !strings.Contains(avisos, trecho) {
			t.Errorf("aviso deveria conter %q: %s", trecho, avisos)
		}
	}
}

func TestMensagemDigitoErradoNaoConsulta(t *testing.T) {
	s := servidorTeste(nil)
	_, corpo := chamar(t, s, "/api/processo?numero=0000832-36.2018.4.01.3202")
	avisos := avisosTexto(corpo)
	if !strings.Contains(avisos, "Não consultamos nenhuma base") {
		t.Errorf("aviso de dígito errado incompleto: %s", avisos)
	}
}

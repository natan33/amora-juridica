package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"portal-processos/backend/internal/datajud"
	"portal-processos/backend/internal/djen"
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

// Red team nº 1: sigiloso da Bahia não vaza pela comparação.
func TestBahiaSigilosoNaoVazaNaComparacao(t *testing.T) {
	resposta := `{"hits":{"total":{"value":1},"hits":[{"_source":{
	  "numeroProcesso":"12345670420248050001","tribunal":"TJBA","grau":"G1",
	  "classe":{"nome":"Classe sigilosa"},"nivelSigilo":1,
	  "movimentos":[{"nome":"Movimento secreto","dataHora":"2026-01-01T00:00:00.000Z"}]
	}}]}}`
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		return 200, resposta, nil
	})
	_, corpo := chamar(t, s, "/api/processo?numero=1234567-04.2024.8.05.0001")
	bruto, _ := json.Marshal(corpo)
	if strings.Contains(string(bruto), "secreto") ||
		strings.Contains(string(bruto), "sigilosa") {
		t.Errorf("sigiloso vazou na resposta: %s", bruto)
	}
	if corpo["encontrado"] != false {
		t.Errorf("sigiloso não pode ser encontrado: %v", corpo)
	}
}

// Red team nº 2: um IP não queima o limite global dos outros.
func TestRateLimitGlobalNaoQueimavelPorUmIP(t *testing.T) {
	s := servidorTeste(func(_ context.Context, _ string,
		_ map[string]string, _ []byte) (int, string, error) {
		return 200, respostaDataJud, nil
	})
	// 60 tentativas do mesmo IP: só 10 passam do limite por IP.
	for i := 0; i < 60; i++ {
		chamar(t, s, "/api/processo?numero="+numeroExemplo)
	}
	// Outro IP ainda consegue consultar.
	req := httptest.NewRequest(http.MethodGet,
		"/api/processo?numero="+numeroExemplo, nil)
	req.RemoteAddr = "203.0.113.9:1234"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("outro IP tomou %d; global foi queimado por um IP só", rec.Code)
	}
}

func TestRedigirDocumentosEEmail(t *testing.T) {
	for _, entrada := range []string{
		"Intimação de 123.456.789-09", "CPF 123 456 789 09",
		"CNPJ 12.345.678/0001-90", "contato fulano@exemplo.com",
	} {
		saida := redigir(entrada)
		if strings.Contains(saida, "123") || strings.Contains(saida, "@") {
			t.Errorf("não redigiu %q -> %q", entrada, saida)
		}
	}
}

func TestPublicacoesDJENRedigidas(t *testing.T) {
	djenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{
			"data_disponibilizacao":"2026-12-10","siglaTribunal":"TRF1",
			"nomeOrgao":"Vara fictícia","tipoComunicacao":"Intimação",
			"numero_processo":"0000832-35.2018.4.01.3202",
			"texto":"Intime-se CPF 123.456.789-09 e-mail a@b.com fone (71) 99999-1234. Prazo de 15 dias.",
			"destinatarios":[{"nome":"Empresa Ficticia LTDA","polo":"PASSIVO",
				"advogados":[{"nome":"Advogada Ficticia","numero_oab":"12345","uf_oab":"BA"}]}],
			"link":"https://comunicaapi.pje.jus.br/certidao/x"}]}`))
	}))
	defer djenSrv.Close()
	s := servidorTeste(func(ctx context.Context, url string, h map[string]string, b []byte) (int, string, error) {
		return 200, respostaDataJud, nil
	})
	s.DJEN = djen.Novo(djen.Opcoes{BaseURL: djenSrv.URL, CacheTTL: -1})
	_, corpo := chamar(t, s, "/api/processo?numero="+numeroExemplo)
	pubs, ok := corpo["publicacoes"].([]any)
	if !ok || len(pubs) != 1 {
		t.Fatalf("publicações inesperadas: %v", corpo["publicacoes"])
	}
	pub := pubs[0].(map[string]any)
	trecho := pub["trecho"].(string) + pub["texto"].(string)
	if !strings.Contains(pub["texto"].(string), "Prazo de 15 dias") {
		t.Errorf("teor completo não veio: %v", pub["texto"])
	}
	dests := pub["destinatarios"].([]any)
	if len(dests) != 1 ||
		dests[0].(map[string]any)["nome"] != "Empresa Ficticia LTDA" ||
		dests[0].(map[string]any)["advogados"].([]any)[0] != "Advogada Ficticia — OAB 12345/BA" {
		t.Errorf("partes/OAB da publicação não exibidos: %v", dests)
	}
	for _, vazamento := range []string{"123.456.789-09", "a@b.com", "99999-1234"} {
		if strings.Contains(trecho, vazamento) {
			t.Errorf("dado sensível vazou: %s em %q", vazamento, trecho)
		}
	}
	// Papel provável: polo PASSIVO da publicação + classe do DataJud
	// (Procedimento Comum) -> réu(ré), sempre rotulado como inferência.
	dest := dests[0].(map[string]any)
	if dest["polo"] != "polo passivo" || dest["polo_original"] != "PASSIVO" ||
		dest["papel_provavel"] != "réu(ré)" ||
		!strings.Contains(dest["papel_origem"].(string), "inferência pela classe") ||
		!strings.Contains(dest["papel_incerteza"].(string), "provável") {
		t.Errorf("papel provável não rotulado: %v", dest)
	}
	if corpo["fontes"].(map[string]any)["djen"] != "ok" {
		t.Errorf("fonte djen inesperada: %v", corpo["fontes"])
	}
}

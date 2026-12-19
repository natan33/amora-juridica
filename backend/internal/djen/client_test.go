package djen

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const numero = "12345670420248050001"

func servidor(t *testing.T, corpo string, status int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("numeroProcesso") != numero {
			t.Errorf("numeroProcesso inesperado: %s", r.URL.RawQuery)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(corpo))
	}))
}

func TestEnvelopeItemsFiltraNumeroExato(t *testing.T) {
	srv := servidor(t, `{"count":2,"items":[
		{"data_disponibilizacao":"2026-12-10","siglaTribunal":"TJBA",
		 "nomeOrgao":"1ª Vara Cível","tipoComunicacao":"Intimação",
		 "numero_processo":"1234567-04.2024.8.05.0001",
		 "texto":"Fica intimado...","link":"https://comunicaapi.pje.jus.br/x",
		 "destinatarios":[{"nome":"Empresa Ficticia LTDA","polo":"PASSIVO",
		   "advogados":[{"nome":"Advogada Ficticia","numero_oab":"12345","uf_oab":"BA"}]}],
		 "destinatarioadvogados":[{"advogado":{"nome":"Advogado Solto","numero_oab":"999","uf_oab":"BA"}}]},
		{"data_disponibilizacao":"2026-12-11","siglaTribunal":"TJBA",
		 "numero_processo":"9999999-99.2024.8.05.0001","texto":"outro"}
	]}`, 200)
	defer srv.Close()
	c := Novo(Opcoes{BaseURL: srv.URL, CacheTTL: -1})
	r := c.Consultar(context.Background(), "1234567-04.2024.8.05.0001")
	if r.Status != "ok" || len(r.Publicacoes) != 1 {
		t.Fatalf("esperava 1 publicação ok, veio %+v", r)
	}
	pub := r.Publicacoes[0]
	if len(pub.Destinatarios) != 2 || pub.Destinatarios[0].Nome != "Empresa Ficticia LTDA" ||
		pub.Destinatarios[0].Advogados[0].OAB != "12345/BA" ||
		pub.Destinatarios[1].Advogados[0].Nome != "Advogado Solto" {
		t.Fatalf("destinatários/partes/OAB não lidos: %+v", pub.Destinatarios)
	}
}

func TestListaPuraENaoEncontrado(t *testing.T) {
	srv := servidor(t, `[]`, 200)
	defer srv.Close()
	c := Novo(Opcoes{BaseURL: srv.URL, CacheTTL: -1})
	if r := c.Consultar(context.Background(), numero); r.Status != "nao_encontrado" {
		t.Fatalf("esperava nao_encontrado, veio %+v", r)
	}
}

func TestErroHTTPDegrada(t *testing.T) {
	srv := servidor(t, `bloqueado`, 403)
	defer srv.Close()
	c := Novo(Opcoes{BaseURL: srv.URL, CacheTTL: -1})
	if r := c.Consultar(context.Background(), numero); r.Status != "erro" || r.OK {
		t.Fatalf("esperava erro degradado, veio %+v", r)
	}
}

func TestCacheEvitaSegundaChamada(t *testing.T) {
	chamadas := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamadas++
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer srv.Close()
	c := Novo(Opcoes{BaseURL: srv.URL, CacheTTL: time.Hour})
	c.Consultar(context.Background(), numero)
	c.Consultar(context.Background(), numero)
	if chamadas != 1 {
		t.Fatalf("cache falhou: %d chamadas", chamadas)
	}
}

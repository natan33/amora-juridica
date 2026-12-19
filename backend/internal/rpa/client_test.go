package rpa

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestConsultarOK(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/consultar" ||
				r.URL.Query().Get("portal") != "tjba-pje" {
				t.Errorf("chamada inesperada: %s", r.URL)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"status":"ok",
				"fonte":"TJBA/PJe (consulta pública via RPA)",
				"numero_formatado":"1234567-04.2024.8.05.0001",
				"url_consulta":"https://exemplo.invalid/",
				"total_movimentacoes":1,
				"ultima_movimentacao":{"data_hora":"2025-01-10T09:30:00-03:00","nome":"Distribuído"},
				"movimentacoes":[{"data_hora":"2025-01-10T09:30:00-03:00","nome":"Distribuído"}]}`))
		}))
	defer servidor.Close()
	cliente := NovoComBase(servidor.URL, 2*time.Second)
	r := cliente.Consultar(context.Background(),
		"1234567-04.2024.8.05.0001", "tjba-pje")
	if !r.OK || r.Status != "ok" || len(r.Movimentacoes) != 1 {
		t.Fatalf("resultado inesperado: %+v", r)
	}
}

func TestConsultarForaDoArDegrada(t *testing.T) {
	cliente := NovoComBase("http://127.0.0.1:1", time.Second)
	r := cliente.Consultar(context.Background(),
		"1234567-04.2024.8.05.0001", "tjba-pje")
	if r.OK || r.Status != "erro" || r.Erro == "" {
		t.Fatalf("deveria degradar com erro explicado: %+v", r)
	}
}

func TestSemRPAURLDesligado(t *testing.T) {
	t.Setenv("RPA_URL", "")
	if Novo() != nil {
		t.Fatal("sem RPA_URL o cliente deve ser nil (portal sem RPA)")
	}
}

package datajud

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"
)

// Número público de exemplo da documentação oficial (fictício aqui).
const numeroExemplo = "0000832-35.2018.4.01.3202"

const respostaExemplo = `{
  "hits": {
    "total": {"value": 1},
    "hits": [{"_source": {
      "numeroProcesso": "00008323520184013202",
      "tribunal": "TRF1", "grau": "G1",
      "classe": {"codigo": 7, "nome": "Procedimento Comum Cível"},
      "assuntos": [{"codigo": 1, "nome": "Assunto fictício"}],
      "orgaoJulgador": {"codigo": 3202, "nome": "Vara fictícia"},
      "dataAjuizamento": "20181029000000",
      "dataHoraUltimaAtualizacao": "2026-12-01T10:00:00.000Z",
      "nivelSigilo": 0, "formato": {"nome": "Eletrônico"},
      "sistema": {"nome": "PJe"},
      "movimentos": [
        {"codigo": 26, "nome": "Distribuição",
         "dataHora": "2018-10-29T00:00:00.000Z"},
        {"codigo": 51, "nome": "Conclusão",
         "dataHora": "2026-11-20T00:00:00.000Z"}
      ]
    }}]
  }
}`

type transporteFalso struct {
	mu       sync.Mutex
	chamadas []string
	resposta func(url string) (int, string)
}

func (t *transporteFalso) executar(_ context.Context, url string,
	_ map[string]string, _ []byte) (int, string, error) {
	t.mu.Lock()
	t.chamadas = append(t.chamadas, url)
	t.mu.Unlock()
	if t.resposta != nil {
		status, texto := t.resposta(url)
		return status, texto, nil
	}
	return 200, respostaExemplo, nil
}

func (t *transporteFalso) totalChamadas() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.chamadas)
}

func clienteTeste(transporte Transporte) *Cliente {
	return Novo(Opcoes{APIKey: "chave-de-teste", Transporte: transporte,
		SemWiki: true})
}

func TestConsultarProcessoNormaliza(t *testing.T) {
	transporte := &transporteFalso{}
	consulta := clienteTeste(transporte.executar).
		ConsultarProcesso(context.Background(), numeroExemplo, "")
	if !consulta.OK || consulta.Alias != "trf1" ||
		consulta.TotalHits != 1 || len(consulta.Processos) != 1 {
		t.Fatalf("consulta inesperada: %+v", consulta)
	}
	processo := consulta.Processos[0]
	if processo.TotalMovimentacoes != 2 ||
		processo.UltimaMovimentacao.Nome != "Conclusão" {
		t.Errorf("movimentações inesperadas: %+v", processo)
	}
	if processo.DataAjuizamento != "2018-10-29T00:00:00-03:00" {
		t.Errorf("data_ajuizamento = %v", processo.DataAjuizamento)
	}
	// A chave nunca aparece na saída serializada.
	dados, _ := json.Marshal(consulta)
	if strings.Contains(string(dados), "chave-de-teste") {
		t.Error("chave vazou na saída")
	}
}

func TestConsultarRejeitaDigitoErradoSemRede(t *testing.T) {
	transporte := &transporteFalso{}
	consulta := clienteTeste(transporte.executar).ConsultarProcesso(
		context.Background(), "0000832-36.2018.4.01.3202", "")
	if consulta.OK || consulta.Erro == "" {
		t.Fatalf("esperava erro de dígito: %+v", consulta)
	}
	if transporte.totalChamadas() != 0 {
		t.Error("não deveria chamar a rede com dígito inválido")
	}
}

func TestCacheEvitaSegundaChamada(t *testing.T) {
	transporte := &transporteFalso{}
	cliente := clienteTeste(transporte.executar)
	primeira := cliente.ConsultarProcesso(context.Background(), numeroExemplo, "")
	segunda := cliente.ConsultarProcesso(context.Background(), numeroExemplo, "")
	if primeira.Cache || !segunda.Cache {
		t.Errorf("cache: primeira=%v segunda=%v", primeira.Cache, segunda.Cache)
	}
	if transporte.totalChamadas() != 1 {
		t.Errorf("chamadas = %d, esperado 1", transporte.totalChamadas())
	}
}

func TestRepeteUmaVezEmErroTransitorio(t *testing.T) {
	tentativas := 0
	transporte := &transporteFalso{resposta: func(string) (int, string) {
		tentativas++
		if tentativas == 1 {
			return 503, "indisponível"
		}
		return 200, respostaExemplo
	}}
	consulta := clienteTeste(transporte.executar).
		ConsultarProcesso(context.Background(), numeroExemplo, "")
	if !consulta.OK || tentativas != 2 {
		t.Errorf("ok=%v tentativas=%d", consulta.OK, tentativas)
	}
}

func TestChaveDaWikiOficial(t *testing.T) {
	transporte := &transporteFalso{resposta: func(url string) (int, string) {
		if strings.Contains(url, "datajud-wiki") {
			return 200, "<p>APIKey atual: Authorization: APIKey " +
				"chavePublicaFicticia1234567890</p>"
		}
		return 200, respostaExemplo
	}}
	t.Setenv("DATAJUD_API_KEY", "")
	cliente := Novo(Opcoes{Transporte: transporte.executar})
	consulta := cliente.ConsultarProcesso(context.Background(), numeroExemplo, "")
	if !consulta.OK || consulta.ChaveOrigem != "wiki oficial do CNJ" {
		t.Errorf("consulta via wiki falhou: %+v", consulta)
	}
	dados, _ := json.Marshal(consulta)
	if strings.Contains(string(dados), "chavePublicaFicticia") {
		t.Error("chave da wiki vazou na saída")
	}
}

func TestSemChaveExplicaErro(t *testing.T) {
	t.Setenv("DATAJUD_API_KEY", "")
	cliente := Novo(Opcoes{Transporte: (&transporteFalso{}).executar,
		SemWiki: true})
	consulta := cliente.ConsultarProcesso(context.Background(), numeroExemplo, "")
	if consulta.OK || !strings.Contains(consulta.Erro, "DATAJUD_API_KEY") {
		t.Errorf("esperava erro de chave: %+v", consulta)
	}
}

func TestResumirAndamento(t *testing.T) {
	consulta := clienteTeste((&transporteFalso{}).executar).
		ConsultarProcesso(context.Background(), numeroExemplo, "")
	agora := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	resumo := ResumirAndamento(consulta, agora)
	if !resumo.OK || !resumo.Encontrado ||
		resumo.Classe != "Procedimento Comum Cível" ||
		resumo.OrgaoJulgador != "Vara fictícia" {
		t.Fatalf("resumo inesperado: %+v", resumo)
	}
	if resumo.DiasDesdeUltimaMovimentacao == nil ||
		*resumo.DiasDesdeUltimaMovimentacao != 30 {
		t.Errorf("dias parado = %v, esperado 30",
			resumo.DiasDesdeUltimaMovimentacao)
	}
}

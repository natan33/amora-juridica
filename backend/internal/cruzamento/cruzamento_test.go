package cruzamento

import (
	"testing"

	"portal-processos/backend/internal/datajud"
	"portal-processos/backend/internal/tjba"
)

// Fixtures fictícias: DataJud parado em março, portal em maio.
func consultaDataJudFicticia() *datajud.Consulta {
	return &datajud.Consulta{
		OK: true, Fonte: "DataJud (CNJ)",
		NumeroFormatado: "1234567-04.2024.8.05.0001",
		Processos: []datajud.Processo{{
			TotalMovimentacoes: 10,
			UltimaMovimentacao: &datajud.Movimentacao{
				Nome: "Conclusão", DataHora: "2026-03-10T09:15:00-03:00",
			},
		}},
	}
}

func resultadoTJBAFicticio() *tjba.Resultado {
	return &tjba.Resultado{
		OK: true, Status: tjba.StatusOK,
		NumeroFormatado:    "1234567-04.2024.8.05.0001",
		TotalMovimentacoes: 14,
		UltimaMovimentacao: &tjba.Movimentacao{
			Nome: "Recebidos os autos", DataHora: "2026-05-20T00:00:00-03:00",
		},
	}
}

func TestCompararPortalAFrente(t *testing.T) {
	comp := Comparar(consultaDataJudFicticia(), resultadoTJBAFicticio())
	if comp.FonteMaisRecente != "TJBA/PJe" {
		t.Fatalf("fonte mais recente = %q", comp.FonteMaisRecente)
	}
	if comp.DiferencaDias == nil || *comp.DiferencaDias != 70 {
		t.Fatalf("diferença = %v, esperado 70 dias", comp.DiferencaDias)
	}
	if comp.UltimaDataJud.Nome != "Conclusão" ||
		comp.UltimaTJBA.Nome != "Recebidos os autos" {
		t.Errorf("últimas inesperadas: %+v / %+v",
			comp.UltimaDataJud, comp.UltimaTJBA)
	}
}

func TestCompararCaptchaMantemDataJudComAviso(t *testing.T) {
	portal := &tjba.Resultado{Status: tjba.StatusBloqueadoCaptcha}
	comp := Comparar(consultaDataJudFicticia(), portal)
	if comp.FonteMaisRecente != "DataJud" {
		t.Fatalf("fonte mais recente = %q", comp.FonteMaisRecente)
	}
	if len(comp.Avisos) == 0 {
		t.Error("deveria avisar do captcha e do possível atraso")
	}
}

func TestCompararNenhumaFonte(t *testing.T) {
	comp := Comparar(
		&datajud.Consulta{OK: false, Erro: "rede"},
		&tjba.Resultado{Status: tjba.StatusNaoEncontrado})
	if comp.FonteMaisRecente != "" || len(comp.Avisos) == 0 {
		t.Fatalf("comparação inesperada: %+v", comp)
	}
}

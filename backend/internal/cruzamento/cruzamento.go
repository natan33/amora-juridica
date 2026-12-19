// Package cruzamento junta as duas fontes públicas de andamento:
// DataJud (base nacional do CNJ, pode atrasar) e a consulta pública
// do tribunal (TJBA/PJe, fonte fresca, pode exigir captcha).
//
// A comparação aponta a movimentação mais recente de cada fonte e a
// diferença entre elas — é assim que se enxerga o atraso do DataJud
// sem chutar: cada fonte fala por si, com status próprio.
package cruzamento

import (
	"context"
	"fmt"
	"time"

	"portal-processos/backend/internal/datajud"
	"portal-processos/backend/internal/tjba"
)

// UltimaDaFonte é a movimentação mais recente vista numa fonte.
type UltimaDaFonte struct {
	Fonte string `json:"fonte"`
	Nome  string `json:"nome,omitempty"`
	// DataHora em ISO 8601, como a fonte entregou/normalizou.
	DataHora           string `json:"data_hora,omitempty"`
	TotalMovimentacoes int    `json:"total_movimentacoes,omitempty"`
	Status             string `json:"status"`
}

// Comparacao resume o cruzamento entre as fontes.
type Comparacao struct {
	UltimaDataJud    *UltimaDaFonte `json:"ultima_datajud,omitempty"`
	UltimaTJBA       *UltimaDaFonte `json:"ultima_tjba,omitempty"`
	FonteMaisRecente string         `json:"fonte_mais_recente,omitempty"`
	// DiferencaDias é quanto a fonte mais recente está à frente da
	// outra (dias inteiros). Só vem quando as duas têm movimentação.
	DiferencaDias *int     `json:"diferenca_dias,omitempty"`
	Avisos        []string `json:"avisos,omitempty"`
}

// Resultado traz as duas consultas íntegras + a comparação.
type Resultado struct {
	NumeroFormatado string            `json:"numero_formatado"`
	DataJud         *datajud.Consulta `json:"datajud"`
	TJBA            *tjba.Resultado   `json:"tjba"`
	Comparacao      Comparacao        `json:"comparacao"`
}

// Consultar roda DataJud e TJBA/PJe para o mesmo número e compara.
// Falha/bloqueio numa fonte não derruba a outra.
func Consultar(ctx context.Context, dj *datajud.Cliente,
	portal *tjba.Cliente, numero, alias string) *Resultado {
	consultaDJ := dj.ConsultarProcesso(ctx, numero, alias)
	resultadoTJ := portal.Consultar(ctx, numero)
	return &Resultado{
		NumeroFormatado: consultaDJ.NumeroFormatado,
		DataJud:         consultaDJ,
		TJBA:            resultadoTJ,
		Comparacao:      Comparar(consultaDJ, resultadoTJ),
	}
}

// Comparar monta a comparação a partir dos dois resultados prontos
// (separado de Consultar para testar sem rede).
func Comparar(dj *datajud.Consulta, portal *tjba.Resultado) Comparacao {
	comp := Comparacao{
		UltimaDataJud: ultimaDataJud(dj),
		UltimaTJBA:    ultimaTJBA(portal),
	}
	dataDJ, okDJ := dataDe(comp.UltimaDataJud)
	dataTJ, okTJ := dataDe(comp.UltimaTJBA)
	switch {
	case okDJ && okTJ:
		dias := int(dataTJ.Sub(dataDJ).Hours() / 24)
		if dias > 0 {
			comp.FonteMaisRecente = "TJBA/PJe"
			comp.DiferencaDias = &dias
			comp.Avisos = append(comp.Avisos, fmt.Sprintf(
				"O portal do TJBA está %d dia(s) à frente do DataJud "+
					"neste processo; para andamento atual, confie no "+
					"portal.", dias))
		} else if dias < 0 {
			negativo := -dias
			comp.FonteMaisRecente = "DataJud"
			comp.DiferencaDias = &negativo
			comp.Avisos = append(comp.Avisos,
				"O DataJud mostra movimentação mais recente que o "+
					"portal nesta consulta (pode ser contagem/layout "+
					"diferente entre as fontes).")
		} else {
			comp.FonteMaisRecente = "empate"
			zero := 0
			comp.DiferencaDias = &zero
			comp.Avisos = append(comp.Avisos,
				"As duas fontes apontam a mesma data de última "+
					"movimentação.")
		}
	case okTJ && !okDJ:
		comp.FonteMaisRecente = "TJBA/PJe"
		comp.Avisos = append(comp.Avisos,
			"Só o portal do TJBA trouxe movimentação; o DataJud não "+
				"encontrou ou falhou nesta consulta.")
	case okDJ && !okTJ:
		comp.FonteMaisRecente = "DataJud"
		if portal != nil && portal.Status == tjba.StatusBloqueadoCaptcha {
			comp.Avisos = append(comp.Avisos,
				"O portal do TJBA exigiu captcha e não foi consultado "+
					"(sem bypass); o DataJud pode estar atrasado em "+
					"relação ao tribunal.")
		} else {
			comp.Avisos = append(comp.Avisos,
				"Só o DataJud trouxe movimentação; confira o status "+
					"do portal no resultado do TJBA.")
		}
	default:
		comp.Avisos = append(comp.Avisos,
			"Nenhuma fonte trouxe movimentação nesta consulta; veja "+
				"o erro/status de cada uma.")
	}
	return comp
}

func ultimaDataJud(dj *datajud.Consulta) *UltimaDaFonte {
	if dj == nil {
		return nil
	}
	ultima := &UltimaDaFonte{Fonte: "DataJud (CNJ)"}
	if !dj.OK {
		ultima.Status = "erro"
		return ultima
	}
	if len(dj.Processos) == 0 || dj.Processos[0].UltimaMovimentacao == nil {
		ultima.Status = "nao_encontrado"
		return ultima
	}
	processo := dj.Processos[0]
	ultima.Status = "ok"
	ultima.TotalMovimentacoes = processo.TotalMovimentacoes
	ultima.Nome = fmt.Sprint(processo.UltimaMovimentacao.Nome)
	ultima.DataHora = fmt.Sprint(processo.UltimaMovimentacao.DataHora)
	return ultima
}

func ultimaTJBA(portal *tjba.Resultado) *UltimaDaFonte {
	if portal == nil {
		return nil
	}
	ultima := &UltimaDaFonte{
		Fonte:              "TJBA/PJe (consulta pública)",
		Status:             portal.Status,
		TotalMovimentacoes: portal.TotalMovimentacoes,
	}
	if portal.UltimaMovimentacao != nil {
		ultima.Nome = portal.UltimaMovimentacao.Nome
		ultima.DataHora = portal.UltimaMovimentacao.DataHora
	}
	return ultima
}

func dataDe(ultima *UltimaDaFonte) (time.Time, bool) {
	if ultima == nil || ultima.DataHora == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05"} {
		if data, err := time.Parse(layout, ultima.DataHora); err == nil {
			return data, true
		}
	}
	return time.Time{}, false
}

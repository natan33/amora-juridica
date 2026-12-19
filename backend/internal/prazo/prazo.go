// Package prazo estima vencimento de prazo processual em dias úteis
// (CPC arts. 219, 220 e 224): publicação é o primeiro dia útil após
// a disponibilização, a contagem começa no dia útil seguinte e o
// recesso forense (20/12 a 20/01) suspende a contagem.
//
// É ESTIMATIVA para conferência: feriado estadual/municipal e
// suspensão por portaria do tribunal não entram sozinhos — quem usa
// informa em FeriadosLocais. Prazo é fatal: conferir no tribunal.
package prazo

import (
	"fmt"
	"time"
)

// Resultado traz a conta aberta, dia a dia, para conferir.
type Resultado struct {
	Disponibilizacao string   `json:"disponibilizacao"`
	Publicacao       string   `json:"publicacao"`
	InicioContagem   string   `json:"inicio_contagem"`
	DiasUteis        int      `json:"dias_uteis"`
	Vencimento       string   `json:"vencimento"`
	DiasContados     []string `json:"dias_contados"`
	Aviso            string   `json:"aviso"`
}

const formato = "2006-01-02"

// feriadosNacionais fixos (mês/dia). Móveis calculados da Páscoa.
var feriadosFixos = map[string]bool{
	"01-01": true, "04-21": true, "05-01": true, "09-07": true,
	"10-12": true, "11-02": true, "11-15": true, "11-20": true,
	"12-25": true,
}

// pascoa pelo algoritmo de Computus (calendário gregoriano).
func pascoa(ano int) time.Time {
	a := ano % 19
	b := ano / 100
	c := ano % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	mes := (h + l - 7*m + 114) / 31
	dia := ((h+l-7*m+114)%31 + 1)
	return time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
}

func feriadoNacional(data time.Time) bool {
	if feriadosFixos[data.Format("01-02")] {
		return true
	}
	p := pascoa(data.Year())
	moveis := []time.Time{
		p.AddDate(0, 0, -48), // segunda de Carnaval (forense)
		p.AddDate(0, 0, -47), // terça de Carnaval
		p.AddDate(0, 0, -2),  // Sexta-feira Santa
		p.AddDate(0, 0, 60),  // Corpus Christi (forense usual)
	}
	for _, feriado := range moveis {
		if data.Equal(feriado) {
			return true
		}
	}
	return false
}

// recessoForense: 20/12 a 20/01 inclusive (CPC art. 220).
func recessoForense(data time.Time) bool {
	mes, dia := data.Month(), data.Day()
	return (mes == time.December && dia >= 20) ||
		(mes == time.January && dia <= 20)
}

func diaUtil(data time.Time, locais map[string]bool) bool {
	semana := data.Weekday()
	if semana == time.Saturday || semana == time.Sunday {
		return false
	}
	return !feriadoNacional(data) && !recessoForense(data) &&
		!locais[data.Format(formato)]
}

func proximoDiaUtil(data time.Time, locais map[string]bool) time.Time {
	seguinte := data.AddDate(0, 0, 1)
	for !diaUtil(seguinte, locais) {
		seguinte = seguinte.AddDate(0, 0, 1)
	}
	return seguinte
}

// Calcular estima o vencimento a partir da disponibilização.
// feriadosLocais no formato AAAA-MM-DD (feriado da comarca, portaria).
func Calcular(disponibilizacao string, dias int, feriadosLocais []string) (*Resultado, error) {
	inicio, err := time.Parse(formato, disponibilizacao)
	if err != nil {
		return nil, fmt.Errorf("data inválida; use AAAA-MM-DD")
	}
	if dias < 1 || dias > 365 {
		return nil, fmt.Errorf("dias deve ficar entre 1 e 365")
	}
	locais := map[string]bool{}
	for _, feriado := range feriadosLocais {
		if _, err := time.Parse(formato, feriado); err != nil {
			return nil, fmt.Errorf("feriado local inválido: %q (use AAAA-MM-DD)", feriado)
		}
		locais[feriado] = true
	}
	publicacao := proximoDiaUtil(inicio, locais)
	contagem := proximoDiaUtil(publicacao, locais)
	contados := []string{contagem.Format(formato)}
	atual := contagem
	for len(contados) < dias {
		atual = proximoDiaUtil(atual, locais)
		contados = append(contados, atual.Format(formato))
	}
	return &Resultado{
		Disponibilizacao: disponibilizacao,
		Publicacao:       publicacao.Format(formato),
		InicioContagem:   contagem.Format(formato),
		DiasUteis:        dias,
		Vencimento:       contados[len(contados)-1],
		DiasContados:     contados,
		Aviso: "Estimativa em dias úteis (CPC arts. 219/220/224), com " +
			"feriados nacionais/forenses usuais e recesso 20/12–20/01. " +
			"Feriado local e suspensão por portaria só entram se " +
			"informados. Confira no tribunal: prazo é fatal.",
	}, nil
}

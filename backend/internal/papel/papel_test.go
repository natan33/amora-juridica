package papel

import (
	"strings"
	"testing"
)

// Dados 100% fictícios; classes são nomes públicos de classe TPU.
func TestDerivarPorClasseEPolo(t *testing.T) {
	casos := []struct {
		classe, ramo, poloBruto, papelEsperado string
	}{
		{"Procedimento Comum Cível", "Justiça Estadual", "A", "autor(a)"},
		{"Procedimento Comum Cível", "Justiça Estadual", "P", "réu(ré)"},
		{"Execução Fiscal", "Justiça Federal", "ATIVO", "exequente"},
		{"Execução de Título Extrajudicial", "Justiça Estadual", "PASSIVO", "executado(a)"},
		{"Cumprimento de Sentença", "Justiça Estadual", "AT", "exequente"},
		{"Embargos à Execução", "Justiça Estadual", "A", "embargante"},
		{"Embargos de Terceiro", "Justiça Estadual", "P", "embargado(a)"},
		{"Reclamação Trabalhista", "Justiça do Trabalho", "A", "reclamante"},
		{"Ação Trabalhista - Rito Ordinário", "Justiça do Trabalho", "P", "reclamada(o)"},
		{"Mandado de Segurança Cível", "Justiça Federal", "A", "impetrante"},
		{"Mandado de Segurança Cível", "Justiça Federal", "P", "impetrado(a) — autoridade coatora"},
		{"Habeas Corpus Criminal", "Justiça Estadual", "A", "impetrante"},
		{"Tutela Antecipada Antecedente", "Justiça Estadual", "P", "requerido(a)"},
		{"Procedimento do Juizado Especial Cível", "Justiça Estadual", "A", "requerente"},
		{"Apelação Cível", "Justiça Estadual", "A", "apelante"},
		{"Agravo de Instrumento", "Justiça Estadual", "P", "agravado(a)"},
		{"Recurso Ordinário Trabalhista", "Justiça do Trabalho", "A", "recorrente"},
		{"Queixa-Crime", "Justiça Estadual", "P", "querelado(a)"},
	}
	for _, c := range casos {
		r := Derivar(c.classe, c.ramo, c.poloBruto, 1)
		if r.Papel != c.papelEsperado {
			t.Errorf("%s polo %s: papel %q, esperado %q",
				c.classe, c.poloBruto, r.Papel, c.papelEsperado)
		}
		if r.Origem != Origem || !strings.Contains(r.Incerteza, "provável") {
			t.Errorf("%s: inferência sem rótulo de provável: %+v", c.classe, r)
		}
		if r.Revisar {
			t.Errorf("%s: não deveria pedir revisão: %+v", c.classe, r)
		}
	}
}

func TestAmbiguoNuncaChuta(t *testing.T) {
	// Classe desconhecida: só polo + revisar, sem papel inventado.
	r := Derivar("Classe Inventada XYZ", "Justiça Estadual", "A", 1)
	if r.Papel != "" || !r.Revisar || r.PoloRotulo != "polo ativo" {
		t.Errorf("classe desconhecida chutou papel: %+v", r)
	}
	// Sem classe (DataJud não achou): idem.
	r = Derivar("", "Justiça Federal", "P", 1)
	if r.Papel != "" || !r.Revisar || r.PoloRotulo != "polo passivo" {
		t.Errorf("sem classe chutou papel: %+v", r)
	}
	// Inventário no polo passivo: sem réu típico -> revisar.
	r = Derivar("Inventário", "Justiça Estadual", "P", 1)
	if r.Papel != "" || !r.Revisar {
		t.Errorf("inventário passivo chutou réu: %+v", r)
	}
	// Polo ausente/desconhecido: revisar, sem polo inventado.
	r = Derivar("Procedimento Comum Cível", "Justiça Estadual", "?", 1)
	if r.Polo != "" || r.Papel != "" || !r.Revisar {
		t.Errorf("polo desconhecido foi inventado: %+v", r)
	}
}

func TestTerceiroNoPoloAtivoIncertezaExplicita(t *testing.T) {
	r := Derivar("Procedimento Comum Cível", "Justiça Estadual", "A", 1)
	if !strings.Contains(r.Incerteza, "terceiro interessado") {
		t.Errorf("polo ativo sem incerteza de terceiro: %q", r.Incerteza)
	}
	r = Derivar("Procedimento Comum Cível", "Justiça Estadual", "A", 4)
	if !strings.Contains(r.Incerteza, "vários destinatários") {
		t.Errorf("muitos no polo ativo sem reforço: %q", r.Incerteza)
	}
	r = Derivar("Procedimento Comum Cível", "Justiça Estadual", "P", 4)
	if strings.Contains(r.Incerteza, "terceiro") {
		t.Errorf("polo passivo com aviso de terceiro do ativo: %q", r.Incerteza)
	}
}

func TestPapelQueJaVeioDaFonte(t *testing.T) {
	r := Derivar("Procedimento Comum Cível", "Justiça Estadual", "EXEQUENTE", 1)
	if r.Papel != "exequente" {
		t.Fatalf("papel da fonte não preservado: %+v", r)
	}
	if r.Polo != "ativo" || !strings.Contains(r.Origem, "como consta") {
		t.Errorf("origem deveria dizer que veio da fonte: %+v", r)
	}
	if strings.Contains(r.Incerteza, "papel provável") {
		t.Errorf("papel da fonte rotulado como inferência: %q", r.Incerteza)
	}
}

func TestNormalizarPoloVariantes(t *testing.T) {
	for bruto, esperado := range map[string]string{
		"A": "ativo", "AT": "ativo", "ATIVO": "ativo", "polo ativo": "ativo",
		"P": "passivo", "PA": "passivo", "PASSIVO": "passivo",
		"polo passivo": "passivo", "": "", "outro": "",
	} {
		if polo, _ := NormalizarPolo(bruto); polo != esperado {
			t.Errorf("NormalizarPolo(%q)=%q, esperado %q", bruto, polo, esperado)
		}
	}
}

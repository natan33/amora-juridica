package cnj

import "testing"

// Números públicos de exemplo da documentação oficial (fictícios aqui).
const (
	trf1  = "0000832-35.2018.4.01.3202"
	trePB = "0600001-04.2025.6.15.0043"
)

func TestParseComESemMascara(t *testing.T) {
	n, err := Parse(trf1)
	if err != nil {
		t.Fatal(err)
	}
	if n.Digitos != "00008323520184013202" {
		t.Errorf("digitos = %s", n.Digitos)
	}
	sem, err := Parse("00008323520184013202")
	if err != nil {
		t.Fatal(err)
	}
	if sem.Formatado() != trf1 {
		t.Errorf("formatado = %s, esperado %s", sem.Formatado(), trf1)
	}
}

func TestDigitoVerificador(t *testing.T) {
	for _, numero := range []string{trf1, trePB} {
		n, err := Parse(numero)
		if err != nil {
			t.Fatal(err)
		}
		if !n.DigitoVerificadorValido() {
			t.Errorf("%s deveria ter dígito verificador válido", numero)
		}
	}
	adulterado, _ := Parse("0000832-36.2018.4.01.3202")
	if adulterado.DigitoVerificadorValido() {
		t.Error("dígito adulterado não deveria conferir")
	}
}

func TestAliasDerivadoDoNumero(t *testing.T) {
	casos := map[string]string{
		trf1:                        "trf1",
		trePB:                       "tre-pb",
		"0000001-74.2026.8.26.0001": "tjsp",
		"0000001-00.2026.8.07.0001": "tjdft",
		"0000001-00.2026.3.00.0000": "stj",
		"0000001-00.2026.5.00.0000": "tst",
		"0000001-00.2026.5.05.0001": "trt5",
		"0000001-00.2026.1.00.0000": "", // STF: sem índice conhecido
	}
	for numero, esperado := range casos {
		n, err := Parse(numero)
		if err != nil {
			t.Fatal(err)
		}
		if got := n.AliasDataJud(); got != esperado {
			t.Errorf("%s: alias = %q, esperado %q", numero, got, esperado)
		}
	}
}

func TestNumeroInvalido(t *testing.T) {
	if _, err := Parse("123"); err == nil {
		t.Fatal("esperava erro para número curto")
	}
	r := Validar("123")
	if r.Valido {
		t.Error("123 não deveria ser válido")
	}
	if r.Erro == "" {
		t.Error("erro deveria explicar o problema")
	}
}

func TestValidarRetornaResumo(t *testing.T) {
	r := Validar(trf1)
	if !r.Valido || r.AliasDataJud != "trf1" || r.Ano != 2018 {
		t.Errorf("resultado inesperado: %+v", r)
	}
	r = Validar("0000832-36.2018.4.01.3202")
	if r.Valido || r.Erro == "" {
		t.Errorf("dígito errado deveria invalidar: %+v", r)
	}
}

func TestExplicarNumero(t *testing.T) {
	e := Explicar(trf1)
	if !e.Valido || e.AnoAjuizamento != 2018 ||
		e.RamoJustica != "Justiça Federal" ||
		e.CodigoUnidadeOrigem != "3202" || len(e.Segmentos) != 6 {
		t.Errorf("explicação inesperada: %+v", e)
	}
	achou := false
	for _, item := range e.NaoRevela {
		if item == "partes e advogados" {
			achou = true
		}
	}
	if !achou {
		t.Error("nao_revela deveria citar partes e advogados")
	}

	estadual := Explicar("0000001-74.2026.8.26.0001")
	if estadual.Tribunal != "Tribunal de Justiça de São Paulo (TJSP)" {
		t.Errorf("tribunal estadual = %q", estadual.Tribunal)
	}
}

// Sequencial alto: base*100 estouraria int64; o módulo dígito a
// dígito tem que validar igual. Número fictício (TJBA).
func TestDigitoVerificadorSequencialAlto(t *testing.T) {
	if !Validar("1234567-04.2024.8.05.0001").Valido {
		t.Error("número fictício com sequencial alto deveria validar")
	}
	if Validar("1234567-05.2024.8.05.0001").Valido {
		t.Error("DD adulterado não deveria validar")
	}
}

package comarca

import "testing"

func TestResolver(t *testing.T) {
	casos := []struct {
		codigo, orgao, quer string
	}{
		// Caso real do dono: TRF1 devolve órgão "Tefé" e código
		// curto 5128 (não é o IBGE 1304203). Nome resolve.
		{"5128", "Tefé", "Tefé/AM"},
		// Código IBGE de 7 dígitos manda, mesmo com órgão genérico.
		{"2927408", "10ª Vara de Relações de Consumo", "Salvador/BA"},
		// Comarca explícita no nome do órgão.
		{"", "1ª Vara Cível da Comarca de Feira de Santana", "Feira de Santana/BA"},
		// Sufixo "de X" validado na tabela.
		{"", "Juizado Especial Cível de Salvador", "Salvador/BA"},
		{"", "Subseção Judiciária de Tefé", "Tefé/AM"},
		// Não inventa: sufixo que não é município.
		{"", "Vara de Execuções Penais", ""},
		{"", "10ª Vara de Relações de Consumo", ""},
		{"", "Turma Recursal", ""},
		{"", "", ""},
		// Código desconhecido/curto sem nome útil: vazio.
		{"9999999", "Vara Única", ""},
		// Nome repetido em várias UFs: sem chutar UF.
		{"", "Bom Jesus", "Bom Jesus"},
	}
	for _, c := range casos {
		got, origem := Resolver(c.codigo, c.orgao)
		if got != c.quer {
			t.Errorf("Resolver(%q, %q) = %q, quer %q", c.codigo, c.orgao, got, c.quer)
		}
		if c.quer != "" && origem != "base nacional CNJ" {
			t.Errorf("Resolver(%q, %q) origem = %q", c.codigo, c.orgao, origem)
		}
		if c.quer == "" && origem != "" {
			t.Errorf("Resolver(%q, %q) origem deveria ser vazia, veio %q", c.codigo, c.orgao, origem)
		}
	}
}

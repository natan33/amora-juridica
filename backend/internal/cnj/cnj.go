// Package cnj valida e interpreta o número único de processo (padrão CNJ).
//
// Formato: NNNNNNN-DD.AAAA.J.TR.OOOO (20 dígitos).
// Sem chamadas de rede: tudo aqui é determinístico e testável offline.
// Espelha o comportamento de odisseu_jud_mcp/cnj.py (versão Python).
package cnj

import (
	"fmt"
	"strconv"
	"strings"
)

// ufPorTR mapeia o código TR (01-27) na Justiça Estadual/Eleitoral:
// ordem alfabética das UFs, com SE=25 e SP=26 (Resolução CNJ 65/2008).
var ufPorTR = map[string]string{
	"01": "ac", "02": "al", "03": "ap", "04": "am", "05": "ba",
	"06": "ce", "07": "df", "08": "es", "09": "go", "10": "ma",
	"11": "mt", "12": "ms", "13": "mg", "14": "pa", "15": "pb",
	"16": "pr", "17": "pe", "18": "pi", "19": "rj", "20": "rn",
	"21": "rs", "22": "ro", "23": "rr", "24": "sc", "25": "se",
	"26": "sp", "27": "to",
}

var ramoPorJ = map[string]string{
	"1": "Supremo Tribunal Federal (STF)",
	"2": "Conselho Nacional de Justiça (CNJ)",
	"3": "Superior Tribunal de Justiça (STJ)",
	"4": "Justiça Federal",
	"5": "Justiça do Trabalho",
	"6": "Justiça Eleitoral",
	"7": "Justiça Militar da União",
	"8": "Justiça Estadual",
	"9": "Justiça Militar Estadual",
}

var nomeUF = map[string]string{
	"ac": "Acre", "al": "Alagoas", "ap": "Amapá", "am": "Amazonas",
	"ba": "Bahia", "ce": "Ceará", "df": "Distrito Federal",
	"es": "Espírito Santo", "go": "Goiás", "ma": "Maranhão",
	"mt": "Mato Grosso", "ms": "Mato Grosso do Sul", "mg": "Minas Gerais",
	"pa": "Pará", "pb": "Paraíba", "pr": "Paraná", "pe": "Pernambuco",
	"pi": "Piauí", "rj": "Rio de Janeiro", "rn": "Rio Grande do Norte",
	"rs": "Rio Grande do Sul", "ro": "Rondônia", "rr": "Roraima",
	"sc": "Santa Catarina", "se": "Sergipe", "sp": "São Paulo",
	"to": "Tocantins",
}

var artigoUF = map[string]string{
	"ac": "do", "al": "de", "ap": "do", "am": "do", "ba": "da",
	"ce": "do", "df": "do", "es": "do", "go": "de", "ma": "do",
	"mt": "de", "ms": "de", "mg": "de", "pa": "do", "pb": "da",
	"pr": "do", "pe": "de", "pi": "do", "rj": "do", "rn": "do",
	"rs": "do", "ro": "de", "rr": "de", "sc": "de", "se": "de",
	"sp": "de", "to": "do",
}

// Numero é um número CNJ já reduzido aos 20 dígitos.
type Numero struct {
	Digitos string
}

// Parse aceita o número com ou sem máscara; exige exatamente 20 dígitos.
func Parse(valor string) (Numero, error) {
	var b strings.Builder
	for _, r := range valor {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digitos := b.String()
	if len(digitos) != 20 {
		return Numero{}, fmt.Errorf(
			"número CNJ deve ter 20 dígitos; recebi %d", len(digitos))
	}
	return Numero{Digitos: digitos}, nil
}

// Formatado devolve NNNNNNN-DD.AAAA.J.TR.OOOO.
func (n Numero) Formatado() string {
	d := n.Digitos
	return fmt.Sprintf("%s-%s.%s.%s.%s.%s",
		d[:7], d[7:9], d[9:13], d[13:14], d[14:16], d[16:20])
}

// Ano é o ano de ajuizamento/distribuição embutido no número.
func (n Numero) Ano() int {
	ano, _ := strconv.Atoi(n.Digitos[9:13])
	return ano
}

// Justica é o dígito J (ramo da Justiça).
func (n Numero) Justica() string { return n.Digitos[13:14] }

// TribunalCodigo é o trecho TR.
func (n Numero) TribunalCodigo() string { return n.Digitos[14:16] }

// UnidadeOrigem é o trecho OOOO (código interno da unidade de origem).
func (n Numero) UnidadeOrigem() string { return n.Digitos[16:20] }

// DigitoVerificadorValido confere o DD pelo módulo 97:
// DD = 98 - ((NNNNNNN AAAA J TR OOOO * 100) mod 97).
// O resto é calculado dígito a dígito: a base tem 18 dígitos e
// base*100 estouraria int64 para sequencial alto.
func (n Numero) DigitoVerificadorValido() bool {
	resto := 0
	for _, r := range n.Digitos[:7] + n.Digitos[9:20] + "00" {
		resto = (resto*10 + int(r-'0')) % 97
	}
	esperado := 98 - resto
	dd, _ := strconv.Atoi(n.Digitos[7:9])
	return esperado == dd
}

// AliasDataJud é o alias do índice do tribunal na API pública do DataJud.
// Devolve "" quando não há índice conhecido (ex.: STF/CNJ); nesses casos
// o chamador pode informar o alias manualmente.
func (n Numero) AliasDataJud() string {
	j, tr := n.Justica(), n.TribunalCodigo()
	trNum, _ := strconv.Atoi(tr)
	switch j {
	case "3":
		if tr == "00" {
			return "stj"
		}
	case "4":
		if trNum >= 1 && trNum <= 6 {
			return fmt.Sprintf("trf%d", trNum)
		}
	case "5":
		if tr == "00" {
			return "tst"
		}
		if trNum >= 1 && trNum <= 24 {
			return fmt.Sprintf("trt%d", trNum)
		}
	case "6":
		if tr == "00" {
			return "tse"
		}
		if uf, ok := ufPorTR[tr]; ok {
			return "tre-" + uf
		}
	case "7":
		return "stm"
	case "8":
		uf, ok := ufPorTR[tr]
		if !ok {
			return ""
		}
		if uf == "df" {
			return "tjdft"
		}
		return "tj" + uf
	case "9":
		return map[string]string{
			"13": "tjmmg", "21": "tjmrs", "26": "tjmsp",
		}[tr]
	}
	return ""
}

// NomeTribunal traduz J+TR para o nome do tribunal, quando conhecido.
func (n Numero) NomeTribunal() string {
	j, tr := n.Justica(), n.TribunalCodigo()
	alias := n.AliasDataJud()
	trNum, _ := strconv.Atoi(tr)
	switch j {
	case "1", "2", "3":
		return ramoPorJ[j]
	case "4":
		if alias != "" {
			return fmt.Sprintf(
				"Tribunal Regional Federal da %dª Região (%s)",
				trNum, strings.ToUpper(alias))
		}
	case "5":
		if tr == "00" {
			return "Tribunal Superior do Trabalho (TST)"
		}
		return fmt.Sprintf(
			"Tribunal Regional do Trabalho da %dª Região (TRT%d)",
			trNum, trNum)
	case "6":
		if tr == "00" {
			return "Tribunal Superior Eleitoral (TSE)"
		}
		if uf, ok := ufPorTR[tr]; ok {
			return fmt.Sprintf("Tribunal Regional Eleitoral %s %s (TRE-%s)",
				artigoUF[uf], nomeUF[uf], strings.ToUpper(uf))
		}
	case "7":
		return "Superior Tribunal Militar (STM)"
	case "8":
		uf, ok := ufPorTR[tr]
		if !ok {
			return ""
		}
		if uf == "df" {
			return "Tribunal de Justiça do Distrito Federal e dos Territórios (TJDFT)"
		}
		return fmt.Sprintf("Tribunal de Justiça %s %s (TJ%s)",
			artigoUF[uf], nomeUF[uf], strings.ToUpper(uf))
	case "9":
		if alias != "" {
			return fmt.Sprintf("Tribunal de Justiça Militar (%s)",
				strings.ToUpper(alias))
		}
	}
	return ""
}

// RamoJustica traduz o dígito J; "" se desconhecido.
func (n Numero) RamoJustica() string { return ramoPorJ[n.Justica()] }

// ResultadoValidacao é a resposta amigável da validação, sem chamar API.
type ResultadoValidacao struct {
	Valido          bool   `json:"valido"`
	NumeroFormatado string `json:"numero_formatado,omitempty"`
	NumeroDigitos   string `json:"numero_digitos,omitempty"`
	Ano             int    `json:"ano,omitempty"`
	AliasDataJud    string `json:"alias_datajud,omitempty"`
	Erro            string `json:"erro,omitempty"`
}

// Validar confere formato e dígito verificador e informa o alias DataJud.
func Validar(valor string) ResultadoValidacao {
	numero, err := Parse(valor)
	if err != nil {
		return ResultadoValidacao{Valido: false, Erro: err.Error()}
	}
	r := ResultadoValidacao{
		Valido:          numero.DigitoVerificadorValido(),
		NumeroFormatado: numero.Formatado(),
		NumeroDigitos:   numero.Digitos,
		Ano:             numero.Ano(),
		AliasDataJud:    numero.AliasDataJud(),
	}
	if !r.Valido {
		r.Erro = "Dígito verificador (módulo 97) não confere."
	}
	return r
}

// Segmento é um trecho do número e o que ele significa.
type Segmento struct {
	Trecho      string `json:"trecho"`
	Significado string `json:"significado"`
}

// Explicacao decodifica o que o próprio número já revela, sem chamar API.
type Explicacao struct {
	Valido              bool       `json:"valido"`
	NumeroFormatado     string     `json:"numero_formatado,omitempty"`
	Resumo              string     `json:"resumo,omitempty"`
	AnoAjuizamento      int        `json:"ano_ajuizamento,omitempty"`
	RamoJustica         string     `json:"ramo_justica,omitempty"`
	Tribunal            string     `json:"tribunal,omitempty"`
	AliasDataJud        string     `json:"alias_datajud,omitempty"`
	CodigoUnidadeOrigem string     `json:"codigo_unidade_origem,omitempty"`
	Segmentos           []Segmento `json:"segmentos,omitempty"`
	NaoRevela           []string   `json:"nao_revela,omitempty"`
	Erro                string     `json:"erro,omitempty"`
}

// Explicar mostra ano, ramo, tribunal e unidade de origem segmento a
// segmento — e o que o número NÃO revela (partes, classe, vara exata,
// andamento; isso só vem da consulta ao tribunal/DataJud).
func Explicar(valor string) Explicacao {
	numero, err := Parse(valor)
	if err != nil {
		return Explicacao{Valido: false, Erro: err.Error()}
	}
	d := numero.Digitos
	unidade := numero.UnidadeOrigem()
	tribunal := numero.NomeTribunal()
	ramo := numero.RamoJustica()
	if ramo == "" {
		ramo = "Ramo não identificado"
	}
	significadoTribunal := "Código do tribunal dentro do ramo."
	if tribunal != "" {
		significadoTribunal = fmt.Sprintf("Tribunal: %s.", tribunal)
	}
	significadoUnidade := "Código interno da unidade de origem " +
		"(comarca/vara/seção) definido pelo tribunal; o número sozinho " +
		"não diz o nome da vara."
	if unidade == "0000" {
		significadoUnidade += " 0000 geralmente indica processo " +
			"originário do próprio tribunal."
	}
	resumo := fmt.Sprintf("Processo distribuído em %d, na %s",
		numero.Ano(), ramo)
	if tribunal != "" {
		resumo += fmt.Sprintf(", no %s", tribunal)
	}
	resumo += fmt.Sprintf(", unidade de origem código %s.", unidade)

	e := Explicacao{
		Valido:              numero.DigitoVerificadorValido(),
		NumeroFormatado:     numero.Formatado(),
		Resumo:              resumo,
		AnoAjuizamento:      numero.Ano(),
		RamoJustica:         ramo,
		Tribunal:            tribunal,
		AliasDataJud:        numero.AliasDataJud(),
		CodigoUnidadeOrigem: unidade,
		Segmentos: []Segmento{
			{d[:7], "Número sequencial do processo na unidade de " +
				"origem, reiniciado a cada ano."},
			{d[7:9], "Dígito verificador (módulo 97), calculado " +
				"dos demais dígitos."},
			{d[9:13], fmt.Sprintf(
				"Ano de ajuizamento/distribuição: %d.", numero.Ano())},
			{numero.Justica(), fmt.Sprintf("Ramo da Justiça: %s.", ramo)},
			{numero.TribunalCodigo(), significadoTribunal},
			{unidade, significadoUnidade},
		},
		NaoRevela: []string{
			"partes e advogados",
			"classe e assunto do processo",
			"nome exato da vara/comarca (só o código interno)",
			"andamento e última movimentação",
		},
	}
	if !e.Valido {
		e.Erro = "Dígito verificador (módulo 97) não confere; " +
			"confira a digitação."
	}
	return e
}

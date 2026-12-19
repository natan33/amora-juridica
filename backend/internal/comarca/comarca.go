// Pacote comarca resolve a comarca/município do órgão julgador a
// partir do que a fonte pública (DataJud/CNJ) devolve, sem inventar:
//
//  1. codigoMunicipioIBGE de 7 dígitos presente na tabela oficial
//     de municípios do IBGE (embutida, municipios.tsv, gerada da
//     API pública servicodados.ibge.gov.br/api/v1/localidades).
//  2. Nome do órgão julgador: "… da Comarca de X", "… de X" ou o
//     próprio nome da localidade (ex.: órgão "Tefé" no TRF1). O
//     candidato só é aceito se existir na tabela do IBGE — assim
//     "Vara de Execuções Penais" não vira comarca inventada.
//     Nome repetido em mais de uma UF volta sem UF (não chuta).
//
// Atenção: o DataJud nem sempre manda o código IBGE de 7 dígitos
// (no TRF1 veio 5128 para Tefé/AM, cujo IBGE é 1304203); por isso
// código curto é ignorado e o nome resolve. Se nada resolver,
// devolve vazio e a ficha mostra "não informado na fonte pública".
package comarca

import (
	_ "embed"
	"regexp"
	"strings"
	"sync"
	"unicode"
)

//go:embed municipios.tsv
var tabelaTSV string

type municipio struct {
	nome string
	uf   string
}

var (
	carregar  sync.Once
	porCodigo map[string]municipio
	porNome   map[string][]municipio
)

func carregarTabela() {
	porCodigo = map[string]municipio{}
	porNome = map[string][]municipio{}
	for _, linha := range strings.Split(tabelaTSV, "\n") {
		partes := strings.Split(linha, "\t")
		if len(partes) != 3 {
			continue
		}
		m := municipio{nome: partes[1], uf: partes[2]}
		porCodigo[partes[0]] = m
		chave := normalizar(m.nome)
		porNome[chave] = append(porNome[chave], m)
	}
}

// normalizar: minúsculas, sem acento, só letras/números/espaço.
func normalizar(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		r = semAcento(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func semAcento(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	case 'ñ':
		return 'n'
	}
	return r
}

var (
	// "1ª Vara Cível da Comarca de Feira de Santana"
	reComarcaDe = regexp.MustCompile(`(?i)comarca\s+(?:de|da|do)\s+(.+)$`)
	// "Juizado Especial Cível de Salvador", "Subseção Judiciária de Tefé"
	reSufixoDe = regexp.MustCompile(`(?i)\s+(?:de|da|do)\s+([^0-9]+)$`)
	// "Juizado Especial Cível - Salvador"
	reSufixoTraco = regexp.MustCompile(`\s+[-–—]\s+([^0-9]+)$`)
	// UF no fim: "Salvador/BA", "Salvador - BA"
	reUFFim = regexp.MustCompile(`(?i)[\s/-]+[A-Z]{2}$`)
)

// palavras que indicam órgão, não localidade sozinha.
var palavrasOrgao = map[string]bool{
	"vara": true, "turma": true, "juizado": true, "tribunal": true,
	"camara": true, "secao": true, "subsecao": true, "gabinete": true,
	"secretaria": true, "juizo": true, "forum": true, "colegio": true,
	"plenario": true, "orgao": true, "unidade": true, "posto": true,
	"central": true, "nucleo": true, "servico": true, "cartorio": true,
}

func limparCandidato(s string) string {
	s = strings.TrimSpace(strings.Trim(s, " .,;:()"))
	s = reUFFim.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

// validar confere o candidato na tabela do IBGE. Único -> Nome/UF;
// repetido em várias UF -> nome como veio, sem chutar a UF;
// inexistente -> vazio.
func validar(candidato string) string {
	achados := porNome[normalizar(candidato)]
	switch len(achados) {
	case 0:
		return ""
	case 1:
		return achados[0].nome + "/" + achados[0].uf
	default:
		// Mesmo nome, UFs diferentes: se o candidato já traz a
		// grafia oficial de um deles, mantém só o nome.
		return achados[0].nome
	}
}

// Resolver devolve a comarca ("Nome/UF" quando a UF é certa) e a
// origem para a ficha, ou ("", "") quando a fonte não permite.
func Resolver(codigoMunicipioIBGE, orgaoJulgador string) (string, string) {
	carregar.Do(carregarTabela)
	codigo := strings.TrimSpace(codigoMunicipioIBGE)
	if len(codigo) == 7 {
		if m, ok := porCodigo[codigo]; ok {
			return m.nome + "/" + m.uf, "base nacional CNJ"
		}
	}
	nome := strings.TrimSpace(orgaoJulgador)
	if nome == "" {
		return "", ""
	}
	// 1) "… da Comarca de X" — explícito; mesmo fora da tabela
	// (comarca pode abranger nome não municipal), aceita como veio.
	if m := reComarcaDe.FindStringSubmatch(nome); m != nil {
		candidato := limparCandidato(m[1])
		if v := validar(candidato); v != "" {
			return v, "base nacional CNJ"
		}
		if candidato != "" {
			return candidato, "base nacional CNJ"
		}
	}
	// 2) Sufixo "de X" / "- X" em nome de órgão, validado no IBGE.
	for _, re := range []*regexp.Regexp{reSufixoDe, reSufixoTraco} {
		if m := re.FindStringSubmatch(nome); m != nil {
			if v := validar(limparCandidato(m[1])); v != "" {
				return v, "base nacional CNJ"
			}
		}
	}
	// 3) Nome do órgão é a própria localidade (ex.: "Tefé"):
	// curto, sem palavra de órgão e existente no IBGE.
	palavras := strings.Fields(normalizar(nome))
	if len(palavras) >= 1 && len(palavras) <= 4 {
		temOrgao := false
		for _, p := range palavras {
			if palavrasOrgao[p] {
				temOrgao = true
			}
		}
		if !temOrgao {
			if v := validar(limparCandidato(nome)); v != "" {
				return v, "base nacional CNJ"
			}
		}
	}
	return "", ""
}

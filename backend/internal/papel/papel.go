// Package papel deriva o papel processual PROVÁVEL de uma parte a
// partir do que a fonte pública realmente entrega: nome + polo
// (DJEN: "A" ativo / "P" passivo) + classe/ramo (DataJud/CNJ).
//
// Regras (pesquisa em docs/qualificacao-processo.md §11 e
// docs/qualificacao-fontes.md):
//   - Nenhuma fonte pública entrega o papel fino (autor × exequente ×
//     reclamante) nem a qualificação civil completa. O papel aqui é
//     inferência pela classe, sempre rotulada como provável.
//   - Classe desconhecida/ambígua -> só "polo ativo/passivo" e
//     Revisar=true. Ambíguo nunca se chuta.
//   - Terceiro interessado vai no polo ativo do DJEN (não há polo de
//     terceiros): polo ativo carrega incerteza explícita.
//   - Gênero não se infere do nome: forma neutra "autor(a)".
package papel

import "strings"

// Origem rotula a inferência em toda exibição.
const Origem = "publicação DJEN + inferência pela classe"

// Resultado da derivação para uma parte.
type Resultado struct {
	Polo       string // "ativo" | "passivo" | "" (fonte não disse)
	PoloRotulo string // "polo ativo" | "polo passivo" | ""
	Papel      string // papel provável; "" quando só dá para dizer o polo
	Origem     string
	Incerteza  string // aviso de provável/terceiro/revisar
	Revisar    bool
}

// papeisDaFonte: quando o campo polo/tipo/qualificação da fonte já
// traz o papel (ex.: "AUTOR"), preserva-se o rótulo e o polo dele.
var papeisDaFonte = map[string]struct{ papel, polo string }{
	"autor": {"autor(a)", "ativo"}, "autora": {"autor(a)", "ativo"},
	"reu": {"réu(ré)", "passivo"}, "re": {"réu(ré)", "passivo"},
	"requerente": {"requerente", "ativo"}, "requerido": {"requerido(a)", "passivo"},
	"requerida": {"requerido(a)", "passivo"},
	"exequente": {"exequente", "ativo"}, "executado": {"executado(a)", "passivo"},
	"executada":  {"executado(a)", "passivo"},
	"reclamante": {"reclamante", "ativo"}, "reclamado": {"reclamada(o)", "passivo"},
	"reclamada":  {"reclamada(o)", "passivo"},
	"impetrante": {"impetrante", "ativo"}, "impetrado": {"impetrado(a)", "passivo"},
	"impetrada": {"impetrado(a)", "passivo"},
	"apelante":  {"apelante", "ativo"}, "apelado": {"apelado(a)", "passivo"},
	"apelada":   {"apelado(a)", "passivo"},
	"agravante": {"agravante", "ativo"}, "agravado": {"agravado(a)", "passivo"},
	"agravada":   {"agravado(a)", "passivo"},
	"embargante": {"embargante", "ativo"}, "embargado": {"embargado(a)", "passivo"},
	"embargada":  {"embargado(a)", "passivo"},
	"recorrente": {"recorrente", "ativo"}, "recorrido": {"recorrido(a)", "passivo"},
	"recorrida":  {"recorrido(a)", "passivo"},
	"querelante": {"querelante", "ativo"}, "querelado": {"querelado(a)", "passivo"},
	"querelada": {"querelado(a)", "passivo"},
}

func semAcento(s string) string {
	r := strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e",
		"í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c")
	return r.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// NormalizarPolo traduz as variantes da fonte: A/AT/ATIVO/polo ativo,
// P/PA/PASSIVO/polo passivo. Devolve também o papel se a fonte já o
// trouxe no lugar do polo. Desconhecido -> ("", "").
func NormalizarPolo(bruto string) (polo, papelDaFonte string) {
	v := semAcento(bruto)
	v = strings.TrimSpace(strings.TrimPrefix(v, "polo "))
	switch v {
	case "a", "at", "ativo", "ativa":
		return "ativo", ""
	case "p", "pa", "passivo", "passiva":
		return "passivo", ""
	}
	if p, ok := papeisDaFonte[v]; ok {
		return p.polo, p.papel
	}
	return "", ""
}

// regra: família de classe -> papéis por polo. Ordem importa: a
// primeira que casar vence (embargos antes de execução, etc.).
type regra struct {
	trechos        []string // algum trecho presente na classe (sem acento)
	ativo          string
	passivo        string
	incerteza      string // nota extra além do "provável"
	revisarPassivo bool   // polo passivo sem papel típico (ex.: inventário)
}

var regras = []regra{
	{[]string{"mandado de seguranca"}, "impetrante",
		"impetrado(a) — autoridade coatora", "", false},
	{[]string{"habeas corpus"}, "impetrante",
		"impetrado(a) — autoridade coatora",
		"o paciente (quem sofre a coação) pode ser outra pessoa", false},
	{[]string{"embargos"}, "embargante", "embargado(a)",
		"quem embarga costuma ser quem estava no polo passivo da execução", false},
	{[]string{"execucao fiscal", "execucao de titulo", "cumprimento de sentenca",
		"execucao"}, "exequente", "executado(a)", "", false},
	{[]string{"apelacao"}, "apelante", "apelado(a)",
		"apelante pode ter sido autor(a) ou réu(ré) na origem", false},
	{[]string{"agravo"}, "agravante", "agravado(a)", "", false},
	{[]string{"recurso"}, "recorrente", "recorrido(a)", "", false},
	{[]string{"queixa-crime", "queixa crime"}, "querelante", "querelado(a)", "", false},
	{[]string{"acao penal", "inquerito", "termo circunstanciado"},
		"autor(a) da ação penal (em regra o Ministério Público)",
		"réu(ré)/acusado(a)", "a vítima não é a autora da ação penal pública", false},
	{[]string{"reclamacao trabalhista", "acao trabalhista", "reclamatoria"},
		"reclamante", "reclamada(o)", "", false},
	{[]string{"inventario", "arrolamento"},
		"requerente/inventariante ou herdeiro(a) interessado(a)", "",
		"inventário em regra não tem réu: herdeiros/meeiro são interessados", true},
	{[]string{"habilitacao"}, "habilitando(a)/sucessor(a)", "requerido(a)",
		"habilitação pode ser de sucessor ou só do advogado: conferir", false},
	{[]string{"tutela", "cautelar", "alvara", "jurisdicao voluntaria",
		"juizado especial", "procedimento do juizado"},
		"requerente", "requerido(a)", "", false},
	{[]string{"procedimento comum", "acao civil publica", "acao popular",
		"procedimento ordinario", "procedimento sumario", "conhecimento",
		"acao de cobranca", "acao monitoria", "usucapiao", "despejo",
		"consignacao", "prestacao de contas"},
		"autor(a)", "réu(ré)", "", false},
}

// Derivar monta o papel provável. classe é o nome da classe do
// DataJud (pode vir vazio); ramo é o ramo da Justiça do número CNJ;
// poloBruto é o campo polo/tipo/qualificação como veio do DJEN;
// totalNoPoloAtivo é quantos destinatários a publicação lista no
// polo ativo (reforça a incerteza de terceiro interessado).
func Derivar(classe, ramo, poloBruto string, totalNoPoloAtivo int) Resultado {
	polo, daFonte := NormalizarPolo(poloBruto)
	r := Resultado{Polo: polo, Origem: Origem}
	if polo != "" {
		r.PoloRotulo = "polo " + polo
	}
	if polo == "" {
		r.Revisar = true
		r.Incerteza = "a publicação não informou o polo desta parte — revisar"
		return r
	}
	if daFonte != "" {
		r.Papel = daFonte
		r.Origem = "publicação DJEN (papel como consta da fonte)"
	} else {
		c := semAcento(classe)
		achou := false
		for _, rg := range regras {
			for _, trecho := range rg.trechos {
				if strings.Contains(c, trecho) {
					achou = true
					if polo == "ativo" {
						r.Papel = rg.ativo
					} else if rg.revisarPassivo {
						r.Revisar = true
					} else {
						r.Papel = rg.passivo
					}
					if rg.incerteza != "" {
						r.Incerteza = rg.incerteza
					}
					break
				}
			}
			if achou {
				break
			}
		}
		if !achou && strings.Contains(semAcento(ramo), "trabalho") &&
			strings.Contains(c, "trabalh") {
			// Ramo trabalhista com classe trabalhista não mapeada acima.
			if polo == "ativo" {
				r.Papel = "reclamante"
			} else {
				r.Papel = "reclamada(o)"
			}
			achou = true
		}
		if !achou {
			r.Revisar = true
			r.Incerteza = "classe não mapeada para papel: mostrando só o polo — revisar"
		}
	}
	// Incerteza explícita: provável, nunca confirmado; terceiro no ativo.
	avisos := []string{}
	if r.Papel != "" && daFonte == "" {
		avisos = append(avisos, "papel provável, não confirmado")
	}
	if r.Incerteza != "" {
		avisos = append(avisos, r.Incerteza)
	}
	if polo == "ativo" {
		if totalNoPoloAtivo >= 3 {
			avisos = append(avisos, "vários destinatários no polo ativo: "+
				"pode haver litisconsorte ou terceiro interessado — conferir")
		} else {
			avisos = append(avisos, "terceiro interessado, quando existe, "+
				"aparece no polo ativo da publicação")
		}
	}
	r.Incerteza = strings.Join(avisos, "; ")
	return r
}

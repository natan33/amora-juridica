// Package tjba consulta a consulta pública do PJe do TJBA (1º grau),
// sem login, como fonte complementar ao DataJud: o portal do tribunal
// costuma estar mais atualizado que a base nacional do CNJ.
//
// Limites deliberados:
//   - Sem bypass de captcha: se o portal exigir captcha (imagem,
//     deslizante, reCAPTCHA etc.), a consulta para e reporta
//     "bloqueado_captcha" com a URL para o humano consultar à mão.
//   - Só movimentações (data/hora + nome). Partes, advogados,
//     identificadores e teor de documentos nunca são extraídos,
//     mesmo que apareçam no HTML da página.
//   - Escopo inicial: Bahia (J=8, TR=05). Outros tribunais têm
//     portais próprios e entram depois, um a um.
package tjba

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"portal-processos/backend/internal/cnj"
)

const (
	// URLConsulta é a consulta pública oficial do PJe/TJBA.
	URLConsulta = "https://consultapublicapje.tjba.jus.br/pje/ConsultaPublica/listView.seam"
	UserAgent   = "portal-processos/0.1.0"
)

// Status possíveis de uma consulta ao portal.
const (
	StatusOK               = "ok"
	StatusBloqueadoCaptcha = "bloqueado_captcha"
	StatusNaoEncontrado    = "nao_encontrado"
	StatusForaDeEscopo     = "fora_de_escopo"
	StatusErro             = "erro"
)

// Movimentacao é um andamento exibido no portal: só data/hora e nome.
type Movimentacao struct {
	DataHora string `json:"data_hora"` // ISO 8601 com -03:00
	Nome     string `json:"nome"`
}

// Resultado é o desfecho da consulta pública (sucesso ou bloqueio
// explicado). OK só é true quando as movimentações foram lidas.
type Resultado struct {
	OK                 bool           `json:"ok"`
	Fonte              string         `json:"fonte"`
	Status             string         `json:"status"`
	NumeroFormatado    string         `json:"numero_formatado"`
	URLConsulta        string         `json:"url_consulta"`
	TotalMovimentacoes int            `json:"total_movimentacoes,omitempty"`
	UltimaMovimentacao *Movimentacao  `json:"ultima_movimentacao,omitempty"`
	Movimentacoes      []Movimentacao `json:"movimentacoes,omitempty"`
	Avisos             []string       `json:"avisos,omitempty"`
	Erro               string         `json:"erro,omitempty"`
}

// Opcoes configura o Cliente. Zero usa os padrões.
type Opcoes struct {
	URLBase    string        // padrão: URLConsulta (testes usam httptest)
	Timeout    time.Duration // padrão: 60s
	HTTPClient *http.Client  // padrão: cliente com jar de cookies
}

// Cliente consulta o portal público do TJBA/PJe.
type Cliente struct {
	urlBase   string
	timeout   time.Duration
	transport http.RoundTripper
}

// Novo cria o cliente com as opções dadas.
func Novo(op Opcoes) *Cliente {
	c := &Cliente{urlBase: op.URLBase, timeout: op.Timeout}
	if op.HTTPClient != nil {
		c.transport = op.HTTPClient.Transport
		if c.timeout <= 0 {
			c.timeout = op.HTTPClient.Timeout
		}
	}
	if c.urlBase == "" {
		// TJBA_CONSULTA_URL permite apontar para outro host oficial
		// do mesmo portal (ex.: pje1g-consulta.tjba.jus.br).
		c.urlBase = os.Getenv("TJBA_CONSULTA_URL")
	}
	if c.urlBase == "" {
		c.urlBase = URLConsulta
	}
	if c.timeout <= 0 {
		c.timeout = 60 * time.Second
	}
	return c
}

// sessao cria cliente+jar novos por consulta: usuários simultâneos
// nunca dividem cookies/ViewState do JSF. Redirect só para o mesmo
// host oficial (anti-SSRF via HTML do portal).
func (c *Cliente) sessao() *http.Client {
	jar, _ := cookiejar.New(nil)
	base, _ := url.Parse(c.urlBase)
	return &http.Client{
		Timeout: c.timeout, Jar: jar, Transport: c.transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("redirecionamentos demais")
			}
			if base == nil || req.URL.Host != base.Host || req.URL.Scheme != base.Scheme {
				return fmt.Errorf("redirecionamento para outro host bloqueado")
			}
			return nil
		},
	}
}

func (c *Cliente) mesmoHost(endereco string) bool {
	base, err1 := url.Parse(c.urlBase)
	alvo, err2 := url.Parse(endereco)
	return err1 == nil && err2 == nil && alvo.Host == base.Host && alvo.Scheme == base.Scheme
}

func (c *Cliente) base(numero string) Resultado {
	return Resultado{
		Fonte:           "TJBA/PJe (consulta pública)",
		NumeroFormatado: numero,
		URLConsulta:     c.urlBase,
	}
}

// Consultar busca as movimentações do processo no portal do TJBA.
// Número fora da Bahia devolve StatusForaDeEscopo sem chamar a rede;
// captcha no portal devolve StatusBloqueadoCaptcha, sem tentar passar.
func (c *Cliente) Consultar(ctx context.Context, numeroTexto string) *Resultado {
	numero, err := cnj.Parse(numeroTexto)
	if err != nil {
		r := c.base(numeroTexto)
		r.Status, r.Erro = StatusErro, err.Error()
		return &r
	}
	r := c.base(numero.Formatado())
	if !numero.DigitoVerificadorValido() {
		r.Status = StatusErro
		r.Erro = "Dígito verificador (módulo 97) não confere."
		return &r
	}
	if numero.Justica() != "8" || numero.TribunalCodigo() != "05" {
		r.Status = StatusForaDeEscopo
		r.Erro = "Consulta pública implementada só para o TJBA " +
			"(Justiça Estadual da Bahia, J=8 TR=05); este número é de " +
			"outro tribunal, que tem portal próprio."
		return &r
	}

	sessao := c.sessao()
	// 1) GET da página de consulta: sessão (cookies) + formulário JSF.
	pagina, status, err := c.requisitar(ctx, sessao, http.MethodGet, c.urlBase, nil)
	if err != nil {
		r.Status, r.Erro = StatusErro, erroRede("abrir a consulta pública", err)
		return &r
	}
	if status != http.StatusOK {
		r.Status, r.Erro = StatusErro,
			fmt.Sprintf("Consulta pública do TJBA respondeu HTTP %d.", status)
		return &r
	}
	if exigeCaptcha(pagina) {
		return c.bloqueadoCaptcha(&r)
	}
	formulario, ok := extrairFormulario(pagina)
	if !ok {
		r.Status, r.Erro = StatusErro,
			"Não encontrei o formulário de consulta na página do TJBA; "+
				"o portal pode ter mudado de layout. Diagnóstico: "+
				diagnosticoPagina(pagina)
		return &r
	}

	// 2) POST do formulário JSF com os trechos do número CNJ.
	valores := formulario.valoresPara(numero)
	destino := resolverURL(c.urlBase, formulario.acao)
	resposta, status, err := c.requisitar(ctx, sessao, http.MethodPost, destino, valores)
	if err != nil {
		r.Status, r.Erro = StatusErro, erroRede("pesquisar", err)
		return &r
	}
	if status != http.StatusOK {
		r.Status, r.Erro = StatusErro,
			fmt.Sprintf("Pesquisa no TJBA respondeu HTTP %d.", status)
		return &r
	}
	if exigeCaptcha(resposta) {
		return c.bloqueadoCaptcha(&r)
	}
	if naoEncontrado(resposta) {
		r.Status = StatusNaoEncontrado
		r.Avisos = append(r.Avisos,
			"O portal não retornou o processo: pode ser sigiloso, de "+
				"outro grau/sistema (ex.: Projudi, SAJ) ou número "+
				"digitado errado. Não prova inexistência.")
		return &r
	}

	// 3) A lista de resultados linka o detalhe; as movimentações
	// podem já estar na própria resposta em alguns layouts.
	detalhe := resposta
	if link := linkDetalhe(resposta); link != "" {
		corpo, statusDetalhe, errDetalhe := c.requisitar(ctx, sessao,
			http.MethodGet, resolverURL(destino, link), nil)
		if errDetalhe == nil && statusDetalhe == http.StatusOK {
			if exigeCaptcha(corpo) {
				return c.bloqueadoCaptcha(&r)
			}
			detalhe = corpo
		}
	}

	movimentacoes := ExtrairMovimentacoes(detalhe)
	if len(movimentacoes) == 0 {
		r.Status = StatusNaoEncontrado
		r.Avisos = append(r.Avisos,
			"A consulta respondeu, mas nenhuma movimentação foi "+
				"reconhecida na página (layout novo ou processo sem "+
				"andamentos públicos). Confira à mão na URL da consulta.")
		return &r
	}
	r.OK = true
	r.Status = StatusOK
	r.TotalMovimentacoes = len(movimentacoes)
	ultima := movimentacoes[len(movimentacoes)-1]
	r.UltimaMovimentacao = &ultima
	r.Movimentacoes = movimentacoes
	r.Avisos = append(r.Avisos,
		"Fonte: portal do tribunal, só data/hora e nome das "+
			"movimentações — sem partes, advogados ou documentos.")
	return &r
}

func (c *Cliente) bloqueadoCaptcha(r *Resultado) *Resultado {
	r.Status = StatusBloqueadoCaptcha
	r.Erro = "O portal do TJBA exigiu captcha nesta consulta e este " +
		"cliente não tenta passar por captcha. Consulte à mão em " +
		c.urlBase + " ou use o DataJud como fonte complementar."
	return r
}

func (c *Cliente) requisitar(ctx context.Context, sessao *http.Client,
	metodo, endereco string, valores url.Values) (string, int, error) {
	if !c.mesmoHost(endereco) {
		return "", 0, fmt.Errorf("endereço fora do host oficial do TJBA bloqueado")
	}
	var corpo io.Reader
	if valores != nil {
		corpo = strings.NewReader(valores.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, metodo, endereco, corpo)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	if valores != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := sessao.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	dados, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", resp.StatusCode, err
	}
	return string(dados), resp.StatusCode, nil
}

func resolverURL(base, referencia string) string {
	if referencia == "" {
		return base
	}
	b, err := url.Parse(base)
	if err != nil {
		return referencia
	}
	ref, err := url.Parse(html.UnescapeString(referencia))
	if err != nil {
		return referencia
	}
	return b.ResolveReference(ref).String()
}

// --- Detecção de captcha e de "não encontrado" ---

var marcadoresCaptcha = []string{
	"captcha", "recaptcha", "hcaptcha", "turnstile", "geetest",
	"não sou um robô", "nao sou um robo", "deslize para",
	"arraste para", "verificação de segurança", "verificacao de seguranca",
}

// exigeCaptcha diz se a página pede prova de humano. Conservador de
// propósito: na dúvida, bloqueia e explica — nunca tenta resolver.
func exigeCaptcha(pagina string) bool {
	baixo := strings.ToLower(pagina)
	for _, marcador := range marcadoresCaptcha {
		if strings.Contains(baixo, marcador) {
			return true
		}
	}
	return false
}

var marcadoresNaoEncontrado = []string{
	"nenhum resultado encontrado", "nenhum processo encontrado",
	"não foram encontrados processos", "nao foram encontrados processos",
	"erro ao consultar processos",
}

func naoEncontrado(pagina string) bool {
	baixo := strings.ToLower(textoLimpo(pagina))
	for _, marcador := range marcadoresNaoEncontrado {
		if strings.Contains(baixo, marcador) {
			return true
		}
	}
	return false
}

// --- Formulário JSF ---

type campo struct {
	nome  string
	valor string
	tipo  string
}

type formularioJSF struct {
	acao   string
	campos []campo
}

var (
	reForm  = regexp.MustCompile(`(?is)<form\b([^>]*)>(.*?)</form>`)
	reInput = regexp.MustCompile(`(?is)<input\b([^>]*)/?>`)
	reAttr  = regexp.MustCompile(`(?i)(\w[\w:-]*)\s*=\s*"([^"]*)"|(\w[\w:-]*)\s*=\s*'([^']*)'`)
)

func atributos(tag string) map[string]string {
	attrs := map[string]string{}
	for _, m := range reAttr.FindAllStringSubmatch(tag, -1) {
		nome, valor := m[1], m[2]
		if nome == "" {
			nome, valor = m[3], m[4]
		}
		attrs[strings.ToLower(nome)] = html.UnescapeString(valor)
	}
	return attrs
}

// extrairFormulario acha o formulário que contém o campo do número do
// processo (layout padrão do PJe: form "fPP" com trechos do CNJ).
func extrairFormulario(pagina string) (formularioJSF, bool) {
	for _, m := range reForm.FindAllStringSubmatch(pagina, -1) {
		attrsForm := atributos(m[1])
		var campos []campo
		temNumero := false
		for _, im := range reInput.FindAllStringSubmatch(m[2], -1) {
			attrs := atributos(im[1])
			nome := attrs["name"]
			if nome == "" {
				continue
			}
			campos = append(campos, campo{nome, attrs["value"],
				strings.ToLower(attrs["type"])})
			baixo := strings.ToLower(nome)
			if strings.Contains(baixo, "numeroprocesso") ||
				strings.Contains(baixo, "numerosequencial") {
				temNumero = true
			}
		}
		if temNumero {
			return formularioJSF{acao: attrsForm["action"], campos: campos}, true
		}
	}
	return formularioJSF{}, false
}

// valoresPara monta o POST: mantém ocultos (ViewState etc.), preenche
// os trechos do CNJ pelo nome do campo e inclui o botão de pesquisa.
func (f formularioJSF) valoresPara(numero cnj.Numero) url.Values {
	d := numero.Digitos
	trechos := map[string]string{
		"numerosequencial":  d[:7],
		"digitoverificador": d[7:9],
		"ano":               d[9:13],
		"ramojustica":       d[13:14],
		"tribunal":          d[14:16],
		"origem":            d[16:20],
	}
	valores := url.Values{}
	botao := ""
	for _, c := range f.campos {
		baixo := strings.ToLower(c.nome)
		switch {
		case c.tipo == "hidden":
			valores.Set(c.nome, c.valor)
		case c.tipo == "submit" || c.tipo == "button" || c.tipo == "image":
			if strings.Contains(baixo, "search") ||
				strings.Contains(baixo, "pesquis") ||
				strings.Contains(baixo, "consultar") {
				botao = c.nome
			}
		default:
			preenchido := false
			for trecho, valor := range trechos {
				if strings.HasSuffix(baixo, trecho) {
					valores.Set(c.nome, valor)
					preenchido = true
					break
				}
			}
			if !preenchido && strings.Contains(baixo, "numeroprocesso") {
				valores.Set(c.nome, numero.Formatado())
			}
		}
	}
	if botao != "" {
		valores.Set(botao, botao)
	}
	return valores
}

// --- Detalhe e movimentações ---

var reHref = regexp.MustCompile(`(?is)<a\b[^>]*href\s*=\s*"([^"]+)"`)

// linkDetalhe acha o link do detalhe do processo na lista de
// resultados (padrões do PJe: idProcesso, Detalhe, listView com id).
func linkDetalhe(pagina string) string {
	for _, m := range reHref.FindAllStringSubmatch(pagina, -1) {
		href := html.UnescapeString(m[1])
		baixo := strings.ToLower(href)
		if strings.Contains(baixo, "idprocesso") ||
			strings.Contains(baixo, "detalhe") {
			return href
		}
	}
	return ""
}

var (
	reTags     = regexp.MustCompile(`(?s)<[^>]+>`)
	reEspacos  = regexp.MustCompile(`\s+`)
	reLinha    = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	reCelula   = regexp.MustCompile(`(?is)<t[dh]\b[^>]*>(.*?)</t[dh]>`)
	reCPF      = regexp.MustCompile(`\b\d{3}\.\d{3}\.\d{3}-\d{2}\b|\b\d{11}\b`)
	reDataHora = regexp.MustCompile(
		`(\d{2})/(\d{2})/(\d{4})(?:\s+(\d{2}):(\d{2})(?::(\d{2}))?)?`)
)

// textoLimpo tira tags e normaliza espaços/entidades.
func textoLimpo(fragmento string) string {
	semTags := reTags.ReplaceAllString(fragmento, " ")
	return strings.TrimSpace(reEspacos.ReplaceAllString(
		html.UnescapeString(semTags), " "))
}

// ExtrairMovimentacoes lê as linhas de tabela com data/hora e devolve
// só data/hora + nome, em ordem cronológica, sem duplicar. Linhas sem
// data (cabeçalho, partes, capa) são ignoradas de propósito.
func ExtrairMovimentacoes(pagina string) []Movimentacao {
	vistas := map[string]bool{}
	var movimentacoes []Movimentacao
	for _, linha := range reLinha.FindAllStringSubmatch(pagina, -1) {
		celulas := reCelula.FindAllStringSubmatch(linha[1], -1)
		if len(celulas) < 2 {
			continue
		}
		var dataISO, nome string
		for _, celula := range celulas {
			texto := textoLimpo(celula[1])
			if dataISO == "" {
				if m := reDataHora.FindStringSubmatch(texto); m != nil &&
					len(texto) <= len(m[0])+2 {
					hora, minuto, segundo := m[4], m[5], m[6]
					if hora == "" {
						hora, minuto, segundo = "00", "00", "00"
					}
					if segundo == "" {
						segundo = "00"
					}
					dataISO = fmt.Sprintf("%s-%s-%sT%s:%s:%s-03:00",
						m[3], m[2], m[1], hora, minuto, segundo)
					continue
				}
			}
			if nome == "" && texto != "" && reDataHora.FindString(texto) == "" {
				nome = texto
			}
		}
		if dataISO == "" || nome == "" {
			continue
		}
		nome = reCPF.ReplaceAllString(nome, "[documento oculto]")
		if runas := []rune(nome); len(runas) > 200 {
			nome = string(runas[:200])
		}
		chave := dataISO + "|" + nome
		if vistas[chave] {
			continue
		}
		vistas[chave] = true
		movimentacoes = append(movimentacoes,
			Movimentacao{DataHora: dataISO, Nome: nome})
	}
	sort.SliceStable(movimentacoes, func(i, j int) bool {
		return movimentacoes[i].DataHora < movimentacoes[j].DataHora
	})
	return movimentacoes
}

// erroRede classifica a falha: conexão derrubada de imediato (EOF/
// reset) costuma ser WAF ou bloqueio geográfico da rede de origem —
// diferente de captcha, e sem contorno legítimo por aqui.
func erroRede(etapa string, err error) string {
	texto := err.Error()
	if strings.Contains(texto, "EOF") ||
		strings.Contains(texto, "connection reset") ||
		strings.Contains(texto, "broken pipe") {
		return fmt.Sprintf("O portal do TJBA derrubou a conexão ao %s "+
			"(provável WAF/bloqueio da rede de origem, não é captcha): %v. "+
			"De uma rede no Brasil ou pelo navegador a consulta costuma "+
			"abrir; o DataJud segue como fonte complementar.", etapa, err)
	}
	return fmt.Sprintf("Falha de rede ao %s no TJBA: %v", etapa, err)
}

var reTitulo = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// diagnosticoPagina resume a estrutura da página (título, formulários
// e nomes de campos — nunca valores) para depurar mudança de layout.
func diagnosticoPagina(pagina string) string {
	titulo := ""
	if m := reTitulo.FindStringSubmatch(pagina); m != nil {
		titulo = textoLimpo(m[1])
	}
	var campos []string
	for _, im := range reInput.FindAllStringSubmatch(pagina, -1) {
		if nome := atributos(im[1])["name"]; nome != "" {
			campos = append(campos, nome)
		}
	}
	if len(campos) > 12 {
		campos = append(campos[:12], "...")
	}
	spa := strings.Contains(pagina, "app-root") ||
		strings.Contains(pagina, "ng-version") ||
		strings.Contains(pagina, "<app-")
	return fmt.Sprintf("título=%q formulários=%d campos=%v spa_js=%v",
		titulo, len(reForm.FindAllString(pagina, -1)), campos, spa)
}

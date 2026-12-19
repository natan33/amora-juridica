// Package api expõe a API HTTP do portal: validação/explicação offline
// do número CNJ e consulta pública (DataJud + TJBA/PJe quando Bahia).
//
// Só biblioteca padrão. Regras do portal:
//   - só dados públicos; CPF/CNPJ/e-mail/telefone sempre redigidos
//     (partes/OAB só como constam da publicação pública do DJEN);
//   - captcha/WAF nunca é contornado: a fonte bloqueada vira aviso;
//   - falha de uma fonte não derruba a outra nem a explicação offline;
//   - o número consultado não vai para o log (só rota/status/duração).
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"portal-processos/backend/internal/cnj"
	"portal-processos/backend/internal/comarca"
	"portal-processos/backend/internal/cruzamento"
	"portal-processos/backend/internal/datajud"
	"portal-processos/backend/internal/djen"
	"portal-processos/backend/internal/papel"
	"portal-processos/backend/internal/prazo"
	"portal-processos/backend/internal/rpa"
	"portal-processos/backend/internal/tjba"
)

// Servidor junta os clientes das fontes e a configuração HTTP.
type Servidor struct {
	DataJud   *datajud.Cliente
	TJBA      *tjba.Cliente
	RPA       *rpa.Cliente  // opcional (RPA_URL); nil = desligado
	DJEN      *djen.Cliente // publicações DJEN; nil = desligado
	Origens   []string      // CORS permitidos (front separado)
	StaticDir string        // build do front; "" = só API
	// LimitePorMinuto por IP nas rotas /api (0 = padrão 30).
	LimitePorMinuto int
	// ConfiarProxy: usar X-Forwarded-For para o IP (só atrás de proxy próprio).
	ConfiarProxy bool

	mu      sync.Mutex
	janelas map[string][]time.Time
	// sem limita consultas em voo (protege as fontes públicas).
	sem chan struct{}
}

// Novo cria o servidor com timeouts curtos: portal para leigo não pode
// ficar girando; se a fonte demora, degrada com mensagem clara.
func Novo() *Servidor {
	origens := []string{"http://localhost:5173", "http://127.0.0.1:5173"}
	if v := os.Getenv("ALLOWED_ORIGINS"); v != "" {
		origens = nil
		for _, o := range strings.Split(v, ",") {
			if o = strings.TrimSpace(o); o != "" {
				origens = append(origens, o)
			}
		}
	}
	static := os.Getenv("STATIC_DIR")
	if static == "" {
		for _, cand := range []string{"web/dist", "../web/dist", "dist"} {
			if st, err := os.Stat(filepath.Join(cand, "index.html")); err == nil && !st.IsDir() {
				static = cand
				break
			}
		}
	}
	return &Servidor{
		DataJud:      datajud.Novo(datajud.Opcoes{Timeout: 45 * time.Second, CacheTTL: time.Hour}),
		TJBA:         tjba.Novo(tjba.Opcoes{Timeout: 20 * time.Second}),
		RPA:          rpa.Novo(),
		DJEN:         djen.Novo(djen.Opcoes{Timeout: 20 * time.Second}),
		Origens:      origens,
		StaticDir:    static,
		ConfiarProxy: os.Getenv("TRUST_PROXY") == "1",
		janelas:      map[string][]time.Time{},
		sem:          make(chan struct{}, 8),
	}
}

// Handler monta as rotas com middlewares.
func (s *Servidor) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/saude", s.saude)
	mux.HandleFunc("GET /api/validar", s.validar)
	mux.HandleFunc("GET /api/processo", s.processo)
	mux.HandleFunc("GET /api/prazo", s.prazo)
	if s.StaticDir != "" {
		mux.HandleFunc("/", s.estatico)
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			escreverJSON(w, http.StatusNotFound, map[string]any{
				"erro": "Rota não encontrada. Use /api/processo?numero=...",
			})
		})
	}
	return s.middleware(mux)
}

func (s *Servidor) middleware(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		if origem := r.Header.Get("Origin"); origem != "" && s.origemPermitida(origem) {
			h.Set("Access-Control-Allow-Origin", origem)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/saude" {
			limite := 30
			chave := s.ipCliente(r)
			if r.URL.Path == "/api/processo" {
				limite = 10 // protege DataJud/TJBA (fontes públicas)
				chave += "|processo"
			}
			// Por IP primeiro: um IP só consome do limite global a
			// própria cota — não derruba a rota para todo mundo.
			if !s.permitirLimite(chave, limite) {
				h.Set("Retry-After", "60")
				escreverJSON(w, http.StatusTooManyRequests, map[string]any{
					"erro": "Muitas consultas seguidas. Espere um minuto e tente de novo.",
				})
				return
			}
			if r.URL.Path == "/api/processo" &&
				!s.permitirLimite("global|processo", 60) {
				h.Set("Retry-After", "60")
				escreverJSON(w, http.StatusTooManyRequests, map[string]any{
					"erro": "Muitas consultas no momento. Espere um minuto e tente de novo.",
				})
				return
			}
		}
		rec := &registrador{ResponseWriter: w, status: http.StatusOK}
		func() {
			defer func() {
				if recuperar := recover(); recuperar != nil {
					rec.status = http.StatusInternalServerError
					escreverJSON(w, http.StatusInternalServerError, map[string]any{
						"erro": "Algo deu errado aqui. Tente de novo em alguns minutos.",
					})
				}
			}()
			proximo.ServeHTTP(rec, r)
		}()
		if r.URL.Path != "/api/saude" {
			// Sem query string: o número do processo não vai para o log.
			fmt.Fprintf(os.Stderr, "%s %q %d %s\n", r.Method, r.URL.Path,
				rec.status, time.Since(inicio).Round(time.Millisecond))
		}
	})
}

func (s *Servidor) origemPermitida(origem string) bool {
	for _, o := range s.Origens {
		if o == origem {
			return true
		}
	}
	return false
}

func (s *Servidor) ipCliente(r *http.Request) string {
	candidato := ""
	if s.ConfiarProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			partes := strings.Split(xff, ",")
			candidato = strings.TrimSpace(partes[len(partes)-1])
		}
	}
	if candidato == "" {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return "desconhecido"
		}
		candidato = ip
	}
	ip := net.ParseIP(candidato)
	if ip == nil {
		return "desconhecido" // header forjado não vira chave livre
	}
	if ip4 := ip.To4(); ip4 != nil {
		return ip4.String()
	}
	// IPv6: agrupa por /64 (rotação de endereço não zera o limite).
	return ip.Mask(net.CIDRMask(64, 128)).String()
}

// permitir é um rate limit simples em memória (janela de 1 minuto).
// Sem Redis: uma instância só no MVP; se escalar, trocar por Redis.
func (s *Servidor) permitirLimite(ip string, limite int) bool {
	if s.LimitePorMinuto > 0 {
		limite = s.LimitePorMinuto
	}
	agora := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.janelas == nil {
		s.janelas = map[string][]time.Time{}
	}
	if len(s.janelas) > 10000 { // expurgo: mapa não cresce sem teto
		for chave, tempos := range s.janelas {
			if len(tempos) == 0 || agora.Sub(tempos[len(tempos)-1]) >= time.Minute {
				delete(s.janelas, chave)
			}
		}
	}
	recentes := s.janelas[ip][:0]
	for _, t := range s.janelas[ip] {
		if agora.Sub(t) < time.Minute {
			recentes = append(recentes, t)
		}
	}
	if len(recentes) >= limite {
		s.janelas[ip] = recentes
		return false
	}
	s.janelas[ip] = append(recentes, agora)
	return true
}

type registrador struct {
	http.ResponseWriter
	status int
}

func (r *registrador) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func escreverJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo)
}

func (s *Servidor) saude(w http.ResponseWriter, r *http.Request) {
	escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "servico": "portal-processos"})
}

// validar: só offline, sempre funciona, mesmo sem internet.
func (s *Servidor) validar(w http.ResponseWriter, r *http.Request) {
	numero := strings.TrimSpace(r.URL.Query().Get("numero"))
	if numero == "" {
		escreverJSON(w, http.StatusBadRequest, map[string]any{
			"erro": "Informe o número do processo: /api/validar?numero=0000000-00.0000.0.00.0000",
		})
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"validacao":  cnj.Validar(numero),
		"explicacao": cnj.Explicar(numero),
	})
}

// MovimentacaoSimples é o que a pessoa leiga vê: quando e o quê.
type MovimentacaoSimples struct {
	DataHora string `json:"data_hora,omitempty"`
	Nome     string `json:"nome"`
}

// ProcessoSimples é a capa limpa, sem complementos nem dados sensíveis.
type ProcessoSimples struct {
	Tribunal              string                `json:"tribunal,omitempty"`
	Grau                  string                `json:"grau,omitempty"`
	Classe                string                `json:"classe,omitempty"`
	Assuntos              []string              `json:"assuntos,omitempty"`
	OrgaoJulgador         string                `json:"orgao_julgador,omitempty"`
	Comarca               string                `json:"comarca,omitempty"`
	ComarcaOrigem         string                `json:"comarca_origem,omitempty"`
	CodigoMunicipioIBGE   string                `json:"codigo_municipio_ibge,omitempty"`
	Sistema               string                `json:"sistema,omitempty"`
	Formato               string                `json:"formato,omitempty"`
	DataAjuizamento       string                `json:"data_ajuizamento,omitempty"`
	UltimaAtualizacaoBase string                `json:"ultima_atualizacao_base,omitempty"`
	TotalMovimentacoes    int                   `json:"total_movimentacoes"`
	UltimaMovimentacao    *MovimentacaoSimples  `json:"ultima_movimentacao,omitempty"`
	Movimentacoes         []MovimentacaoSimples `json:"movimentacoes"`
}

// RespostaProcesso é o contrato com o front.
// TJBAExposto é só o que a tela usa: sem erro interno/diagnóstico.
type TJBAExposto struct {
	OK                 bool                  `json:"ok"`
	Status             string                `json:"status"`
	URLConsulta        string                `json:"url_consulta"`
	TotalMovimentacoes int                   `json:"total_movimentacoes,omitempty"`
	UltimaMovimentacao *MovimentacaoSimples  `json:"ultima_movimentacao,omitempty"`
	Movimentacoes      []MovimentacaoSimples `json:"movimentacoes,omitempty"`
}

// DestinatarioSimples: parte/advogado como na publicação pública,
// com redação defensiva de documento/e-mail/telefone.
type DestinatarioSimples struct {
	Nome string `json:"nome,omitempty"`
	// Polo normalizado ("polo ativo"/"polo passivo"); PoloOriginal
	// preserva o rótulo como veio da publicação ("A", "ATIVO"...).
	Polo         string `json:"polo,omitempty"`
	PoloOriginal string `json:"polo_original,omitempty"`
	// PapelProvavel é inferência pela classe (pacote papel), nunca
	// fato: vem sempre com origem e incerteza. Vazio = só o polo.
	PapelProvavel  string   `json:"papel_provavel,omitempty"`
	PapelOrigem    string   `json:"papel_origem,omitempty"`
	PapelIncerteza string   `json:"papel_incerteza,omitempty"`
	Revisar        bool     `json:"revisar,omitempty"`
	Advogados      []string `json:"advogados,omitempty"` // "Nome — OAB 12345/BA"
}

// PublicacaoSimples é a publicação do DJEN como a tela mostra:
// teor completo redigido (só documento/e-mail/telefone), partes/OAB
// como no diário e link oficial.
type PublicacaoSimples struct {
	Data          string                `json:"data,omitempty"`
	Tribunal      string                `json:"tribunal,omitempty"`
	Orgao         string                `json:"orgao,omitempty"`
	Tipo          string                `json:"tipo,omitempty"`
	Trecho        string                `json:"trecho,omitempty"`
	Texto         string                `json:"texto,omitempty"`
	Link          string                `json:"link,omitempty"`
	Destinatarios []DestinatarioSimples `json:"destinatarios,omitempty"`
}

type RespostaProcesso struct {
	Explicacao   cnj.Explicacao         `json:"explicacao"`
	Encontrado   bool                   `json:"encontrado"`
	Processo     *ProcessoSimples       `json:"processo,omitempty"`
	TJBA         *TJBAExposto           `json:"tjba,omitempty"`
	RPA          *TJBAExposto           `json:"rpa,omitempty"`
	Publicacoes  []PublicacaoSimples    `json:"publicacoes,omitempty"`
	Comparacao   *cruzamento.Comparacao `json:"comparacao,omitempty"`
	Fontes       map[string]string      `json:"fontes"`
	Avisos       []string               `json:"avisos"`
	ConsultadoEm string                 `json:"consultado_em"`
}

const maxMovimentacoes = 200

func textoDe(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case map[string]any:
		for _, chave := range []string{"nome", "descricao", "codigo"} {
			if s, ok := t[chave].(string); ok && s != "" {
				return s
			}
			if n, ok := t[chave].(float64); ok {
				return strconv.FormatInt(int64(n), 10)
			}
		}
		return ""
	case float64:
		return strconv.FormatInt(int64(t), 10)
	default:
		return fmt.Sprint(t)
	}
}

func sigiloso(p datajud.Processo) bool {
	switch v := p.NivelSigilo.(type) {
	case nil:
		return false // campo ausente: DataJud sempre envia; não esconder tudo
	case float64:
		return v > 0
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return true // tipo inesperado: fail-closed
		}
		return n > 0
	default:
		return true // ex.: true — na dúvida, não exibe
	}
}

// Redação defensiva: texto livre das fontes nunca exibe documento
// ou e-mail, mesmo se a fonte embutir dado pessoal no nome.
var (
	reCPF   = regexp.MustCompile(`\b\d{3}[.\s]?\d{3}[.\s]?\d{3}[-\s]?\d{2}\b|\b\d{11}\b`)
	reCNPJ  = regexp.MustCompile(`\b\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}\b|\b\d{14}\b`)
	reEmail = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+`)
	reFone  = regexp.MustCompile(`\(?\b\d{2}\)?[\s-]?9?\d{4}[-\s]\d{4}\b`)
)

func redigir(texto string) string {
	texto = reCNPJ.ReplaceAllString(texto, "[documento oculto]")
	texto = reCPF.ReplaceAllString(texto, "[documento oculto]")
	texto = reEmail.ReplaceAllString(texto, "[e-mail oculto]")
	return reFone.ReplaceAllString(texto, "[telefone oculto]")
}

func soDigitosTexto(v string) string {
	var b strings.Builder
	for _, r := range v {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func simplificar(p datajud.Processo) *ProcessoSimples {
	s := &ProcessoSimples{
		Tribunal:              redigir(textoDe(p.Tribunal)),
		Grau:                  redigir(textoDe(p.Grau)),
		Classe:                redigir(textoDe(p.Classe)),
		OrgaoJulgador:         redigir(textoDe(p.OrgaoJulgador)),
		DataAjuizamento:       textoDe(p.DataAjuizamento),
		UltimaAtualizacaoBase: textoDe(p.UltimaAtualizacaoBase),
		Sistema:               redigir(textoDe(p.Sistema)),
		Formato:               redigir(textoDe(p.Formato)),
		TotalMovimentacoes:    p.TotalMovimentacoes,
		Movimentacoes:         []MovimentacaoSimples{},
	}
	if orgao, ok := p.OrgaoJulgador.(map[string]any); ok {
		s.CodigoMunicipioIBGE = textoDe(orgao["codigoMunicipioIBGE"])
	}
	// Comarca a partir do município do órgão julgador (código IBGE
	// ou nome do órgão validado na tabela do IBGE), sem inventar.
	s.Comarca, s.ComarcaOrigem = comarca.Resolver(
		s.CodigoMunicipioIBGE, s.OrgaoJulgador)
	for _, a := range p.Assuntos {
		if nome := redigir(textoDe(a)); nome != "" {
			s.Assuntos = append(s.Assuntos, nome)
		}
	}
	movs := make([]MovimentacaoSimples, 0, len(p.Movimentacoes))
	for _, m := range p.Movimentacoes {
		nome := redigir(textoDe(m.Nome))
		if nome == "" {
			continue
		}
		movs = append(movs, MovimentacaoSimples{DataHora: textoDe(m.DataHora), Nome: nome})
	}
	// Mais recente primeiro: é o que a pessoa quer ver.
	sort.SliceStable(movs, func(i, j int) bool { return movs[i].DataHora > movs[j].DataHora })
	if len(movs) > maxMovimentacoes {
		movs = movs[:maxMovimentacoes]
	}
	s.Movimentacoes = movs
	if len(movs) > 0 {
		ultima := movs[0]
		s.UltimaMovimentacao = &ultima
	}
	return s
}

// validarRPA não confia no contrato do serviço RPA: status em
// allowlist, teto de itens, nome redigido/truncado, número conferido
// e link só https em host oficial .jus.br.
func validarRPA(r *rpa.Resultado, numeroFormatado string) (*TJBAExposto, string) {
	permitidos := map[string]bool{
		"ok": true, "bloqueado_captcha": true, "nao_encontrado": true,
		"fora_de_escopo": true, "erro": true,
	}
	if r == nil || !permitidos[r.Status] ||
		(r.NumeroFormatado != "" && r.NumeroFormatado != numeroFormatado) {
		return &TJBAExposto{OK: false, Status: "erro"}, "erro"
	}
	exposto := &TJBAExposto{OK: r.OK && r.Status == "ok", Status: r.Status}
	if u, err := url.Parse(r.URLConsulta); err == nil &&
		u.Scheme == "https" && strings.HasSuffix(u.Hostname(), ".jus.br") {
		exposto.URLConsulta = r.URLConsulta
	}
	movs := r.Movimentacoes
	if len(movs) > maxMovimentacoes {
		movs = movs[:maxMovimentacoes]
	}
	for _, m := range movs {
		nome := redigir(m.Nome)
		if len(nome) > 200 {
			nome = nome[:200]
		}
		exposto.Movimentacoes = append(exposto.Movimentacoes,
			MovimentacaoSimples{DataHora: m.DataHora, Nome: nome})
	}
	exposto.TotalMovimentacoes = len(exposto.Movimentacoes)
	if r.UltimaMovimentacao != nil && len(exposto.Movimentacoes) > 0 {
		ultima := exposto.Movimentacoes[len(exposto.Movimentacoes)-1]
		exposto.UltimaMovimentacao = &ultima
	}
	return exposto, r.Status
}

// processo: explicação offline sempre + fontes públicas em paralelo.
func (s *Servidor) processo(w http.ResponseWriter, r *http.Request) {
	numeroTexto := strings.TrimSpace(r.URL.Query().Get("numero"))
	if len(numeroTexto) > 40 {
		escreverJSON(w, http.StatusBadRequest, map[string]any{
			"erro": "Número do processo inválido. Confira e tente de novo.",
		})
		return
	}
	if numeroTexto == "" {
		escreverJSON(w, http.StatusBadRequest, map[string]any{
			"erro": "Informe o número do processo.",
		})
		return
	}
	explicacao := cnj.Explicar(numeroTexto)
	if explicacao.NumeroFormatado == "" {
		// Nem 20 dígitos: erro de digitação, sem chamar fonte nenhuma.
		escreverJSON(w, http.StatusBadRequest, map[string]any{
			"erro":       "O número do processo tem 20 dígitos. Confira e tente de novo.",
			"explicacao": explicacao,
		})
		return
	}
	resp := RespostaProcesso{
		Explicacao: explicacao,
		Fontes:     map[string]string{},
		Avisos: []string{
			"Consulta pública e gratuita. Não é aconselhamento jurídico.",
			"A base nacional (DataJud/CNJ) pode estar atrasada em relação ao site do tribunal.",
		},
	}
	if !explicacao.Valido {
		resp.Fontes["datajud"] = "nao_consultado"
		resp.Avisos = append(resp.Avisos,
			"Esse número não passou na conferência (dígito verificador): "+
				"provavelmente algum dígito foi copiado ou digitado errado. "+
				"Não consultamos nenhuma base. Confira o número no documento "+
				"e tente de novo.")
		escreverJSON(w, http.StatusOK, resp)
		return
	}

	if s.sem != nil {
		select {
		case s.sem <- struct{}{}:
			defer func() { <-s.sem }()
		case <-time.After(2 * time.Second):
			w.Header().Set("Retry-After", "60")
			escreverJSON(w, http.StatusTooManyRequests, map[string]any{
				"erro": "Muitas consultas ao mesmo tempo. Espere um minuto e tente de novo.",
			})
			return
		case <-r.Context().Done():
			return
		}
	}
	// DataJud é lento/instável (ainda mais de fora do Brasil): o limite
	// precisa caber a consulta externa mais lenta (45s) com folga.
	limite := 50 * time.Second
	ctx, cancelar := context.WithTimeout(r.Context(), limite)
	defer cancelar()

	type resultadoDJ struct{ c *datajud.Consulta }
	type resultadoTJ struct{ r *tjba.Resultado }
	canalDJ := make(chan resultadoDJ, 1)
	canalTJ := make(chan resultadoTJ, 1)
	go func() {
		defer func() {
			if recover() != nil {
				canalDJ <- resultadoDJ{&datajud.Consulta{OK: false, Erro: "falha interna"}}
			}
		}()
		canalDJ <- resultadoDJ{s.DataJud.ConsultarProcesso(ctx, numeroTexto, "")}
	}()
	ehBahia := explicacao.AliasDataJud == "tjba"
	if ehBahia {
		go func() {
			defer func() {
				if recover() != nil {
					canalTJ <- resultadoTJ{&tjba.Resultado{Status: tjba.StatusErro}}
				}
			}()
			canalTJ <- resultadoTJ{s.TJBA.Consultar(ctx, numeroTexto)}
		}()
	}
	type resultadoRPA struct{ r *rpa.Resultado }
	canalRPA := make(chan resultadoRPA, 1)
	usarRPA := ehBahia && s.RPA != nil
	if usarRPA {
		go func() {
			defer func() {
				if recover() != nil {
					canalRPA <- resultadoRPA{&rpa.Resultado{Status: "erro"}}
				}
			}()
			canalRPA <- resultadoRPA{s.RPA.Consultar(ctx, numeroTexto, "tjba-pje")}
		}()
	}
	type resultadoDJEN struct{ r *djen.Resultado }
	canalDJEN := make(chan resultadoDJEN, 1)
	if s.DJEN != nil {
		go func() {
			defer func() {
				if recover() != nil {
					canalDJEN <- resultadoDJEN{&djen.Resultado{Status: "erro"}}
				}
			}()
			canalDJEN <- resultadoDJEN{s.DJEN.Consultar(ctx, numeroTexto)}
		}()
	}
	consulta := (<-canalDJ).c
	var portal *tjba.Resultado
	if ehBahia {
		portal = (<-canalTJ).r
		exposto := &TJBAExposto{OK: portal.OK, Status: portal.Status,
			URLConsulta:        portal.URLConsulta,
			TotalMovimentacoes: portal.TotalMovimentacoes}
		for _, m := range portal.Movimentacoes {
			exposto.Movimentacoes = append(exposto.Movimentacoes,
				MovimentacaoSimples{DataHora: m.DataHora, Nome: redigir(m.Nome)})
		}
		if portal.UltimaMovimentacao != nil {
			exposto.UltimaMovimentacao = &MovimentacaoSimples{
				DataHora: portal.UltimaMovimentacao.DataHora,
				Nome:     redigir(portal.UltimaMovimentacao.Nome)}
		}
		resp.TJBA = exposto
		resp.Fontes["tjba"] = portal.Status
	} else {
		resp.Fontes["tjba"] = "fora_de_escopo"
		resp.Avisos = append(resp.Avisos,
			"Este processo não é da Bahia, então a consulta direta no "+
				"portal do TJBA não se aplica a ele. A base nacional "+
				"(DataJud/CNJ) cobre tribunais de todo o Brasil e foi ela "+
				"que consultamos aqui.")
	}

	if usarRPA {
		resultadoRPA := (<-canalRPA).r
		resp.RPA, resp.Fontes["rpa"] = validarRPA(resultadoRPA, explicacao.NumeroFormatado)
		if resp.RPA.OK && len(resp.RPA.Movimentacoes) > 0 {
			resp.Encontrado = true
		}
	} else if s.RPA == nil {
		resp.Fontes["rpa"] = "desligado"
	}

	// Só aceita hit do número exato e sem sigilo. Calculado antes do
	// DJEN porque a classe (DataJud) alimenta o papel provável das
	// partes da publicação; sigiloso não entra nem como classe.
	digitosPedido := soDigitosTexto(numeroTexto)
	var exatos []datajud.Processo
	for _, proc := range consulta.Processos {
		if soDigitosTexto(textoDe(proc.NumeroProcesso)) == digitosPedido && !sigiloso(proc) {
			exatos = append(exatos, proc)
		}
	}
	classeProcesso := ""
	if len(exatos) > 0 {
		classeProcesso = redigir(textoDe(exatos[0].Classe))
	}

	if s.DJEN != nil {
		resultadoDJEN := (<-canalDJEN).r
		resp.Fontes["djen"] = resultadoDJEN.Status
		for _, pub := range resultadoDJEN.Publicacoes {
			trecho := redigir(strings.Join(strings.Fields(pub.Texto), " "))
			if len(trecho) > 600 {
				trecho = trecho[:600] + "…"
			}
			texto := redigir(strings.TrimSpace(pub.Texto))
			if len(texto) > 20000 { // teto defensivo do teor exibido
				texto = texto[:20000] + "… [teor truncado; veja o diário oficial]"
			}
			simples := PublicacaoSimples{
				Data: pub.DataDisponibilizacao, Tribunal: redigir(pub.Tribunal),
				Orgao: redigir(pub.Orgao), Tipo: redigir(pub.Tipo),
				Trecho: trecho, Texto: texto,
			}
			totalAtivo := 0
			for _, dest := range pub.Destinatarios {
				if polo, _ := papel.NormalizarPolo(dest.Polo); polo == "ativo" && dest.Nome != "" {
					totalAtivo++
				}
			}
			for _, dest := range pub.Destinatarios {
				d := DestinatarioSimples{Nome: redigir(dest.Nome)}
				if dest.Nome != "" {
					// Parte: polo normalizado + papel provável rotulado.
					// Advogado solto (sem nome de parte) não ganha papel.
					r := papel.Derivar(classeProcesso, explicacao.RamoJustica,
						dest.Polo, totalAtivo)
					d.Polo = r.PoloRotulo
					if bruto := redigir(strings.TrimSpace(dest.Polo)); bruto != "" &&
						!strings.EqualFold(bruto, r.PoloRotulo) {
						d.PoloOriginal = bruto
					}
					d.PapelProvavel = r.Papel
					d.PapelOrigem = r.Origem
					d.PapelIncerteza = r.Incerteza
					d.Revisar = r.Revisar
				}
				for _, adv := range dest.Advogados {
					rotulo := redigir(adv.Nome)
					if adv.OAB != "" {
						rotulo += " — OAB " + redigir(adv.OAB)
					}
					d.Advogados = append(d.Advogados, strings.TrimSpace(rotulo))
				}
				simples.Destinatarios = append(simples.Destinatarios, d)
			}
			if u, err := url.Parse(pub.Link); err == nil &&
				u.Scheme == "https" && strings.HasSuffix(u.Hostname(), ".jus.br") {
				simples.Link = pub.Link
			}
			resp.Publicacoes = append(resp.Publicacoes, simples)
		}
		if len(resp.Publicacoes) > 0 {
			resp.Encontrado = true
			resp.Avisos = append(resp.Avisos,
				"Publicação no Diário de Justiça Eletrônico Nacional (DJEN) "+
					"não é confirmação de leitura: prazo se confere no diário "+
					"oficial e com o advogado do caso.")
		}
	} else {
		resp.Fontes["djen"] = "desligado"
	}

	if ehBahia && portal != nil {
		// Cruzamento só com hit exato e sem sigilo já filtrado:
		// sigiloso/outro número nunca vaza pela comparação.
		filtrada := *consulta
		filtrada.Processos = exatos
		comp := cruzamento.Comparar(&filtrada, portal)
		resp.Comparacao = &comp
	}
	switch {
	case explicacao.AliasDataJud == "":
		resp.Fontes["datajud"] = "sem_consulta_publica"
		resp.Avisos = append(resp.Avisos,
			"O tribunal deste número não está na base nacional de consulta "+
				"pública (DataJud/CNJ), então não conseguimos buscar o "+
				"andamento por aqui. Isso não quer dizer que o processo não "+
				"existe: consulte direto no site oficial do tribunal "+
				"indicado acima, na área de consulta processual pública.")
	case consulta.OK && len(exatos) > 0:
		resp.Encontrado = true
		resp.Processo = simplificar(exatos[0])
		resp.Fontes["datajud"] = "ok"
		if len(exatos) > 1 {
			graus := []string{}
			for _, proc := range exatos {
				if g := textoDe(proc.Grau); g != "" {
					graus = append(graus, g)
				}
			}
			resp.Avisos = append(resp.Avisos, fmt.Sprintf(
				"Esse número aparece em %d registros (graus: %s). Mostrando o primeiro; o andamento pode variar entre instâncias.",
				len(exatos), strings.Join(graus, ", ")))
		}
		if resp.Processo.TotalMovimentacoes > len(resp.Processo.Movimentacoes) &&
			len(resp.Processo.Movimentacoes) >= maxMovimentacoes {
			resp.Avisos = append(resp.Avisos,
				fmt.Sprintf("Mostrando as %d movimentações mais recentes de %d.",
					maxMovimentacoes, resp.Processo.TotalMovimentacoes))
		}
	case consulta.OK:
		resp.Fontes["datajud"] = "nao_encontrado"
		resp.Avisos = append(resp.Avisos,
			"Não encontramos esse processo na base nacional (DataJud/CNJ). "+
				"Isso não quer dizer que ele não existe: ele pode estar em "+
				"sigilo (processo sigiloso não aparece em consulta pública), "+
				"ainda não ter sido enviado pelo tribunal para a base "+
				"nacional, ou a base estar atrasada. Para confirmar, consulte "+
				"no site oficial do tribunal indicado acima ou fale com o "+
				"advogado do caso.")
	default:
		resp.Fontes["datajud"] = "erro"
		resp.Avisos = append(resp.Avisos,
			"Não conseguimos consultar a base nacional agora. Tente de novo em alguns minutos ou consulte direto no site do tribunal.")
	}
	// TJBA achou mesmo se DataJud não: encontrado também.
	if portal != nil && portal.OK {
		resp.Encontrado = true
	}
	for _, aviso := range consulta.Avisos {
		if !strings.Contains(aviso, "pode estar atrasada") &&
			!strings.Contains(aviso, "Zero resultados") {
			resp.Avisos = append(resp.Avisos, aviso)
		}
	}
	resp.ConsultadoEm = time.Now().Format(time.RFC3339)
	escreverJSON(w, http.StatusOK, resp)
}

// estatico serve o build do React com fallback de SPA.
func (s *Servidor) estatico(w http.ResponseWriter, r *http.Request) {
	caminho := filepath.Clean("/" + r.URL.Path)
	for _, parte := range strings.Split(caminho, "/") {
		if strings.HasPrefix(parte, ".") && parte != "." {
			escreverJSON(w, http.StatusNotFound, map[string]any{"erro": "Rota não encontrada."})
			return
		}
	}
	arquivo := filepath.Join(s.StaticDir, caminho)
	if real, err := filepath.EvalSymlinks(arquivo); err == nil {
		if base, err := filepath.EvalSymlinks(s.StaticDir); err == nil &&
			real != base && !strings.HasPrefix(real, base+string(filepath.Separator)) {
			escreverJSON(w, http.StatusNotFound, map[string]any{"erro": "Rota não encontrada."})
			return
		}
		arquivo = real
	}
	if st, err := os.Stat(arquivo); err == nil && !st.IsDir() {
		if strings.HasPrefix(caminho, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFile(w, r, arquivo)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		escreverJSON(w, http.StatusNotFound, map[string]any{"erro": "Rota não encontrada."})
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, filepath.Join(s.StaticDir, "index.html"))
}

// prazo estima vencimento em dias úteis (CPC). Offline e instantâneo:
// /api/prazo?data=2026-03-02&dias=5&feriados=2026-03-05,2026-03-06
func (s *Servidor) prazo(w http.ResponseWriter, r *http.Request) {
	consulta := r.URL.Query()
	dias, err := strconv.Atoi(consulta.Get("dias"))
	if consulta.Get("data") == "" || err != nil {
		escreverJSON(w, http.StatusBadRequest, map[string]any{
			"erro": "Informe data (disponibilização, AAAA-MM-DD) e dias. " +
				"Ex.: /api/prazo?data=2026-03-02&dias=5",
		})
		return
	}
	var feriados []string
	if v := consulta.Get("feriados"); v != "" {
		feriados = strings.Split(v, ",")
		if len(feriados) > 100 {
			escreverJSON(w, http.StatusBadRequest, map[string]any{
				"erro": "Informe no máximo 100 feriados locais.",
			})
			return
		}
	}
	resultado, err := prazo.Calcular(consulta.Get("data"), dias, feriados)
	if err != nil {
		escreverJSON(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
		return
	}
	escreverJSON(w, http.StatusOK, resultado)
}

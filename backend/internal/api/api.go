// Package api expõe a API HTTP do portal: validação/explicação offline
// do número CNJ e consulta pública (DataJud + TJBA/PJe quando Bahia).
//
// Só biblioteca padrão. Regras do portal:
//   - só dados públicos; nunca CPF/documentos/partes;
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
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"portal-processos/backend/internal/cnj"
	"portal-processos/backend/internal/cruzamento"
	"portal-processos/backend/internal/datajud"
	"portal-processos/backend/internal/tjba"
)

// Servidor junta os clientes das fontes e a configuração HTTP.
type Servidor struct {
	DataJud   *datajud.Cliente
	TJBA      *tjba.Cliente
	Origens   []string // CORS permitidos (front separado)
	StaticDir string   // build do front; "" = só API
	// LimitePorMinuto por IP nas rotas /api (0 = padrão 30).
	LimitePorMinuto int
	// ConfiarProxy: usar X-Forwarded-For para o IP (só atrás de proxy próprio).
	ConfiarProxy bool

	mu      sync.Mutex
	janelas map[string][]time.Time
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
		DataJud:      datajud.Novo(datajud.Opcoes{Timeout: 12 * time.Second}),
		TJBA:         tjba.Novo(tjba.Opcoes{Timeout: 10 * time.Second}),
		Origens:      origens,
		StaticDir:    static,
		ConfiarProxy: os.Getenv("TRUST_PROXY") == "1",
		janelas:      map[string][]time.Time{},
	}
}

// Handler monta as rotas com middlewares.
func (s *Servidor) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/saude", s.saude)
	mux.HandleFunc("GET /api/validar", s.validar)
	mux.HandleFunc("GET /api/processo", s.processo)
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
			"default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'")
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
			if !s.permitir(s.ipCliente(r)) {
				h.Set("Retry-After", "60")
				escreverJSON(w, http.StatusTooManyRequests, map[string]any{
					"erro": "Muitas consultas seguidas. Espere um minuto e tente de novo.",
				})
				return
			}
		}
		proximo.ServeHTTP(w, r)
		// Sem query string: o número do processo não vai para o log.
		fmt.Fprintf(os.Stderr, "%s %s %s\n", r.Method, r.URL.Path,
			time.Since(inicio).Round(time.Millisecond))
	})
}

func (s *Servidor) origemPermitida(origem string) bool {
	for _, o := range s.Origens {
		if o == origem || o == "*" {
			return true
		}
	}
	return false
}

func (s *Servidor) ipCliente(r *http.Request) string {
	if s.ConfiarProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			return strings.TrimSpace(strings.Split(xff, ",")[0])
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// permitir é um rate limit simples em memória (janela de 1 minuto).
// Sem Redis: uma instância só no MVP; se escalar, trocar por Redis.
func (s *Servidor) permitir(ip string) bool {
	limite := s.LimitePorMinuto
	if limite <= 0 {
		limite = 30
	}
	agora := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.janelas == nil {
		s.janelas = map[string][]time.Time{}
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
	DataAjuizamento       string                `json:"data_ajuizamento,omitempty"`
	UltimaAtualizacaoBase string                `json:"ultima_atualizacao_base,omitempty"`
	TotalMovimentacoes    int                   `json:"total_movimentacoes"`
	UltimaMovimentacao    *MovimentacaoSimples  `json:"ultima_movimentacao,omitempty"`
	Movimentacoes         []MovimentacaoSimples `json:"movimentacoes"`
}

// RespostaProcesso é o contrato com o front.
type RespostaProcesso struct {
	Explicacao cnj.Explicacao         `json:"explicacao"`
	Encontrado bool                   `json:"encontrado"`
	Processo   *ProcessoSimples       `json:"processo,omitempty"`
	TJBA       *tjba.Resultado        `json:"tjba,omitempty"`
	Comparacao *cruzamento.Comparacao `json:"comparacao,omitempty"`
	Fontes     map[string]string      `json:"fontes"`
	Avisos     []string               `json:"avisos"`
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

func simplificar(p datajud.Processo) *ProcessoSimples {
	s := &ProcessoSimples{
		Tribunal:              textoDe(p.Tribunal),
		Grau:                  textoDe(p.Grau),
		Classe:                textoDe(p.Classe),
		OrgaoJulgador:         textoDe(p.OrgaoJulgador),
		DataAjuizamento:       textoDe(p.DataAjuizamento),
		UltimaAtualizacaoBase: textoDe(p.UltimaAtualizacaoBase),
		TotalMovimentacoes:    p.TotalMovimentacoes,
		Movimentacoes:         []MovimentacaoSimples{},
	}
	for _, a := range p.Assuntos {
		if nome := textoDe(a); nome != "" {
			s.Assuntos = append(s.Assuntos, nome)
		}
	}
	movs := make([]MovimentacaoSimples, 0, len(p.Movimentacoes))
	for _, m := range p.Movimentacoes {
		nome := textoDe(m.Nome)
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

// processo: explicação offline sempre + fontes públicas em paralelo.
func (s *Servidor) processo(w http.ResponseWriter, r *http.Request) {
	numeroTexto := strings.TrimSpace(r.URL.Query().Get("numero"))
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
			"O dígito verificador não confere: provavelmente algum número foi digitado errado.")
		escreverJSON(w, http.StatusOK, resp)
		return
	}

	ctx, cancelar := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancelar()

	type resultadoDJ struct{ c *datajud.Consulta }
	type resultadoTJ struct{ r *tjba.Resultado }
	canalDJ := make(chan resultadoDJ, 1)
	canalTJ := make(chan resultadoTJ, 1)
	go func() { canalDJ <- resultadoDJ{s.DataJud.ConsultarProcesso(ctx, numeroTexto, "")} }()
	ehBahia := explicacao.AliasDataJud == "tjba"
	if ehBahia {
		go func() { canalTJ <- resultadoTJ{s.TJBA.Consultar(ctx, numeroTexto)} }()
	}
	consulta := (<-canalDJ).c
	var portal *tjba.Resultado
	if ehBahia {
		portal = (<-canalTJ).r
		resp.TJBA = portal
		resp.Fontes["tjba"] = portal.Status
		comp := cruzamento.Comparar(consulta, portal)
		resp.Comparacao = &comp
	} else {
		resp.Fontes["tjba"] = "fora_de_escopo"
	}

	switch {
	case consulta.OK && len(consulta.Processos) > 0:
		resp.Encontrado = true
		resp.Processo = simplificar(consulta.Processos[0])
		resp.Fontes["datajud"] = "ok"
		if resp.Processo.TotalMovimentacoes > len(resp.Processo.Movimentacoes) &&
			len(resp.Processo.Movimentacoes) >= maxMovimentacoes {
			resp.Avisos = append(resp.Avisos,
				fmt.Sprintf("Mostrando as %d movimentações mais recentes de %d.",
					maxMovimentacoes, resp.Processo.TotalMovimentacoes))
		}
	case consulta.OK:
		resp.Fontes["datajud"] = "nao_encontrado"
		resp.Avisos = append(resp.Avisos,
			"Não encontramos esse processo na base nacional. Isso não prova que ele não existe: pode estar em sigilo, ainda não ter sido enviado pelo tribunal ou a base estar atrasada.")
	default:
		resp.Fontes["datajud"] = "erro"
		resp.Avisos = append(resp.Avisos,
			"Não conseguimos consultar a base nacional agora. Tente de novo em alguns minutos ou consulte direto no site do tribunal.")
	}
	resp.Avisos = append(resp.Avisos, consulta.Avisos...)
	escreverJSON(w, http.StatusOK, resp)
}

// estatico serve o build do React com fallback de SPA.
func (s *Servidor) estatico(w http.ResponseWriter, r *http.Request) {
	caminho := filepath.Clean("/" + r.URL.Path)
	arquivo := filepath.Join(s.StaticDir, caminho)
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

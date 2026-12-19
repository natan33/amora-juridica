// Package datajud é o cliente da API pública do DataJud (CNJ),
// só com biblioteca padrão.
//
// Cuidados incorporados (espelhando a versão Python):
//   - A chave pública vem de DATAJUD_API_KEY ou da wiki oficial do CNJ
//     e nunca aparece na saída nem em log.
//   - Timeout generoso (a latência da API é instável) e no máximo uma
//     repetição em erro transitório (5xx).
//   - Cache curto em memória, seguro para uso concorrente.
//   - O resultado deixa explícito o que a fonte não entrega: sem partes,
//     advogados ou teor de decisões, e a base pode estar atrasada em
//     relação ao site do tribunal.
package datajud

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"portal-processos/backend/internal/cnj"
)

const (
	BaseURL    = "https://api-publica.datajud.cnj.jus.br"
	WikiAcesso = "https://datajud-wiki.cnj.jus.br/api-publica/acesso/"
	UserAgent  = "portal-processos/0.1.0"
)

// Transporte executa uma requisição HTTP e devolve status e corpo.
// Injetável para testes sem rede.
type Transporte func(ctx context.Context, url string,
	headers map[string]string, body []byte) (status int, texto string, err error)

// Opcoes configura o Cliente. Zero usa os padrões da versão Python.
type Opcoes struct {
	APIKey            string        // padrão: env DATAJUD_API_KEY
	Timeout           time.Duration // padrão: 60s
	Transporte        Transporte    // padrão: net/http
	BuscarChaveNaWiki bool          // padrão: true (use SemWiki para desligar)
	SemWiki           bool
	CacheTTL          time.Duration // padrão: 300s; negativo desliga
}

// Cliente consulta a API pública do DataJud. Seguro para concorrência.
type Cliente struct {
	timeout    time.Duration
	transporte Transporte
	buscarWiki bool
	cacheTTL   time.Duration

	mu          sync.Mutex
	apiKey      string
	chaveOrigem string
	cache       map[string]entradaCache
}

type entradaCache struct {
	quando    time.Time
	resultado *Consulta
}

// Novo cria o cliente com as opções dadas.
func Novo(op Opcoes) *Cliente {
	c := &Cliente{
		timeout:    op.Timeout,
		transporte: op.Transporte,
		buscarWiki: !op.SemWiki,
		cacheTTL:   op.CacheTTL,
		cache:      make(map[string]entradaCache),
	}
	if c.timeout <= 0 {
		c.timeout = 60 * time.Second
	}
	if c.transporte == nil {
		c.transporte = transporteHTTP(c.timeout)
	}
	if c.cacheTTL == 0 {
		c.cacheTTL = 300 * time.Second
	}
	c.apiKey = op.APIKey
	if c.apiKey == "" {
		c.apiKey = os.Getenv("DATAJUD_API_KEY")
	}
	if c.apiKey != "" {
		c.chaveOrigem = "ambiente"
	}
	return c
}

func transporteHTTP(timeout time.Duration) Transporte {
	httpClient := &http.Client{Timeout: timeout}
	return func(ctx context.Context, url string,
		headers map[string]string, body []byte) (int, string, error) {
		metodo := http.MethodGet
		var corpo io.Reader
		if body != nil {
			metodo = http.MethodPost
			corpo = strings.NewReader(string(body))
		}
		req, err := http.NewRequestWithContext(ctx, metodo, url, corpo)
		if err != nil {
			return 0, "", err
		}
		for nome, valor := range headers {
			req.Header.Set(nome, valor)
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			return 0, "", err
		}
		defer resp.Body.Close()
		dados, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		if err != nil {
			return resp.StatusCode, "", err
		}
		return resp.StatusCode, string(dados), nil
	}
}

var (
	reTagsHTML  = regexp.MustCompile(`<[^>]+>`)
	reEspacos   = regexp.MustCompile(`\s+`)
	reChaveWiki = regexp.MustCompile(
		`(?i)APIKey atual\s*:\s*Authorization:\s*APIKey\s+([A-Za-z0-9+/=_-]{20,})`)
)

// obterChave devolve a chave da env ou busca a pública na wiki oficial.
// A chave nunca é registrada em log nem devolvida ao chamador.
func (c *Cliente) obterChave(ctx context.Context) string {
	c.mu.Lock()
	chave := c.apiKey
	c.mu.Unlock()
	if chave != "" {
		return chave
	}
	if !c.buscarWiki {
		return ""
	}
	status, texto, err := c.transporte(ctx, WikiAcesso,
		map[string]string{"User-Agent": UserAgent}, nil)
	if err != nil || status != http.StatusOK {
		return ""
	}
	limpo := reTagsHTML.ReplaceAllString(texto, " ")
	limpo = strings.ReplaceAll(limpo, "&quot;", `"`)
	limpo = strings.ReplaceAll(limpo, "&amp;", "&")
	limpo = reEspacos.ReplaceAllString(limpo, " ")
	m := reChaveWiki.FindStringSubmatch(limpo)
	if m == nil {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.apiKey == "" {
		c.apiKey = m[1]
		c.chaveOrigem = "wiki oficial do CNJ"
	}
	return c.apiKey
}

// Movimentacao é um andamento normalizado do DataJud.
type Movimentacao struct {
	Codigo                any   `json:"codigo"`
	Nome                  any   `json:"nome"`
	DataHora              any   `json:"data_hora"`
	OrgaoJulgador         any   `json:"orgao_julgador"`
	ComplementosTabelados []any `json:"complementos_tabelados"`
}

// Processo é a capa + movimentações normalizadas de um hit do DataJud.
type Processo struct {
	NumeroProcesso        any            `json:"numero_processo"`
	Tribunal              any            `json:"tribunal"`
	Grau                  any            `json:"grau"`
	Classe                any            `json:"classe"`
	Assuntos              []any          `json:"assuntos"`
	OrgaoJulgador         any            `json:"orgao_julgador"`
	DataAjuizamento       any            `json:"data_ajuizamento"`
	UltimaAtualizacaoBase any            `json:"data_hora_ultima_atualizacao_base"`
	NivelSigilo           any            `json:"nivel_sigilo"`
	Formato               any            `json:"formato"`
	Sistema               any            `json:"sistema"`
	TotalMovimentacoes    int            `json:"total_movimentacoes"`
	UltimaMovimentacao    *Movimentacao  `json:"ultima_movimentacao"`
	Movimentacoes         []Movimentacao `json:"movimentacoes"`
}

// Consulta é o resultado de ConsultarProcesso (sucesso ou erro explicado).
type Consulta struct {
	OK              bool       `json:"ok"`
	Fonte           string     `json:"fonte"`
	Alias           string     `json:"alias,omitempty"`
	NumeroFormatado string     `json:"numero_formatado"`
	Status          int        `json:"status,omitempty"`
	TempoMS         int64      `json:"tempo_ms,omitempty"`
	ChaveOrigem     string     `json:"chave_origem,omitempty"`
	TotalHits       int        `json:"total_hits,omitempty"`
	Processos       []Processo `json:"processos,omitempty"`
	Avisos          []string   `json:"avisos,omitempty"`
	Cache           bool       `json:"cache"`
	Erro            string     `json:"erro,omitempty"`
}

// ConsultarProcesso busca capa + movimentações em ordem cronológica.
// alias vazio deriva do próprio número CNJ.
func (c *Cliente) ConsultarProcesso(ctx context.Context,
	numeroTexto, alias string) *Consulta {
	numero, err := cnj.Parse(numeroTexto)
	if err != nil {
		return &Consulta{OK: false, Fonte: "DataJud (CNJ)",
			NumeroFormatado: numeroTexto, Erro: err.Error()}
	}
	if alias == "" {
		alias = numero.AliasDataJud()
	}
	base := Consulta{Fonte: "DataJud (CNJ)", Alias: alias,
		NumeroFormatado: numero.Formatado()}
	if !numero.DigitoVerificadorValido() {
		base.Erro = "Dígito verificador (módulo 97) não confere."
		return &base
	}
	if alias == "" {
		base.Erro = "Tribunal sem índice conhecido na API pública do " +
			"DataJud (ex.: STF/CNJ). Informe o alias manualmente se souber."
		return &base
	}
	chaveCache := numero.Digitos + "|" + alias
	if c.cacheTTL > 0 {
		c.mu.Lock()
		guardado, ok := c.cache[chaveCache]
		c.mu.Unlock()
		if ok && time.Since(guardado.quando) < c.cacheTTL {
			copia := *guardado.resultado
			copia.Cache = true
			return &copia
		}
	}
	chave := c.obterChave(ctx)
	if chave == "" {
		base.Erro = "DATAJUD_API_KEY não definida e não foi possível " +
			"obter a chave pública na wiki oficial do CNJ."
		return &base
	}
	url := fmt.Sprintf("%s/api_publica_%s/_search", BaseURL, alias)
	headers := map[string]string{
		"Authorization": "APIKey " + chave,
		"Content-Type":  "application/json",
		"Accept":        "application/json",
		"User-Agent":    UserAgent,
	}
	body, _ := json.Marshal(map[string]any{
		"query": map[string]any{
			"match": map[string]any{"numeroProcesso": numero.Digitos},
		},
	})
	inicio := time.Now()
	status, texto, err := c.transporte(ctx, url, headers, body)
	if err == nil && status >= 500 { // uma única repetição transitória
		status, texto, err = c.transporte(ctx, url, headers, body)
	}
	base.TempoMS = time.Since(inicio).Milliseconds()
	base.Status = status
	if err != nil {
		base.Erro = fmt.Sprintf("Falha de rede ao consultar o DataJud: %v", err)
		return &base
	}
	if status != http.StatusOK {
		erro := reEspacos.ReplaceAllString(texto, " ")
		if len(erro) > 500 {
			erro = erro[:500]
		}
		base.Erro = erro
		return &base
	}
	var payload struct {
		Hits struct {
			Total struct {
				Value *int `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source map[string]any `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal([]byte(texto), &payload); err != nil {
		base.Erro = "Resposta do DataJud não é JSON válido."
		return &base
	}
	processos := make([]Processo, 0, len(payload.Hits.Hits))
	for _, hit := range payload.Hits.Hits {
		processos = append(processos, normalizarProcesso(hit.Source))
	}
	avisos := []string{}
	if len(processos) == 0 {
		avisos = append(avisos,
			"DataJud não encontrou o processo neste tribunal: pode ser "+
				"sigiloso, de outro tribunal/alias ou ainda não carregado "+
				"na base nacional. Zero resultados não prova inexistência.")
	}
	avisos = append(avisos,
		"A base do DataJud pode estar atrasada em relação ao site do "+
			"tribunal; confira a data da última movimentação antes de "+
			"concluir o andamento.")
	totalHits := len(processos)
	if payload.Hits.Total.Value != nil {
		totalHits = *payload.Hits.Total.Value
	}
	c.mu.Lock()
	origem := c.chaveOrigem
	c.mu.Unlock()
	resultado := base
	resultado.OK = true
	resultado.ChaveOrigem = origem
	resultado.TotalHits = totalHits
	resultado.Processos = processos
	resultado.Avisos = avisos
	if c.cacheTTL > 0 {
		c.mu.Lock()
		// Expira e limita o cache: número consultado não fica retido
		// além do TTL nem o mapa cresce sem teto.
		agora := time.Now()
		for chave, entrada := range c.cache {
			if agora.Sub(entrada.quando) >= c.cacheTTL {
				delete(c.cache, chave)
			}
		}
		if len(c.cache) < 500 {
			copia := resultado
			c.cache[chaveCache] = entradaCache{agora, &copia}
		}
		c.mu.Unlock()
	}
	return &resultado
}

var reDataCompacta = regexp.MustCompile(
	`^(\d{4})(\d{2})(\d{2})(\d{2})(\d{2})(\d{2})$`)

// NormalizarData converte '20181029000000' (horário de Brasília) para
// ISO; qualquer outro valor volta como veio.
func NormalizarData(valor any) any {
	if valor == nil {
		return nil
	}
	texto, ok := valor.(string)
	if !ok {
		return valor
	}
	if m := reDataCompacta.FindStringSubmatch(texto); m != nil {
		return fmt.Sprintf("%s-%s-%sT%s:%s:%s-03:00",
			m[1], m[2], m[3], m[4], m[5], m[6])
	}
	return texto
}

func normalizarProcesso(fonte map[string]any) Processo {
	movimentacoes := []Movimentacao{}
	if lista, ok := fonte["movimentos"].([]any); ok {
		for _, item := range lista {
			mov, _ := item.(map[string]any)
			complementos, _ := mov["complementosTabelados"].([]any)
			if complementos == nil {
				complementos = []any{}
			}
			movimentacoes = append(movimentacoes, Movimentacao{
				Codigo:                mov["codigo"],
				Nome:                  mov["nome"],
				DataHora:              NormalizarData(mov["dataHora"]),
				OrgaoJulgador:         mov["orgaoJulgador"],
				ComplementosTabelados: complementos,
			})
		}
	}
	sort.SliceStable(movimentacoes, func(i, j int) bool {
		return fmt.Sprint(movimentacoes[i].DataHora) <
			fmt.Sprint(movimentacoes[j].DataHora)
	})
	assuntos, _ := fonte["assuntos"].([]any)
	if assuntos == nil {
		assuntos = []any{}
	}
	p := Processo{
		NumeroProcesso:        fonte["numeroProcesso"],
		Tribunal:              fonte["tribunal"],
		Grau:                  fonte["grau"],
		Classe:                fonte["classe"],
		Assuntos:              assuntos,
		OrgaoJulgador:         fonte["orgaoJulgador"],
		DataAjuizamento:       NormalizarData(fonte["dataAjuizamento"]),
		UltimaAtualizacaoBase: NormalizarData(fonte["dataHoraUltimaAtualizacao"]),
		NivelSigilo:           fonte["nivelSigilo"],
		Formato:               fonte["formato"],
		Sistema:               fonte["sistema"],
		TotalMovimentacoes:    len(movimentacoes),
		Movimentacoes:         movimentacoes,
	}
	if len(movimentacoes) > 0 {
		ultima := movimentacoes[len(movimentacoes)-1]
		p.UltimaMovimentacao = &ultima
	}
	return p
}

// Resumo é o andamento resumido de forma determinística (sem LLM).
type Resumo struct {
	OK                          bool          `json:"ok"`
	Encontrado                  bool          `json:"encontrado"`
	Numero                      string        `json:"numero,omitempty"`
	NumeroFormatado             string        `json:"numero_formatado,omitempty"`
	Tribunal                    any           `json:"tribunal,omitempty"`
	Grau                        any           `json:"grau,omitempty"`
	Classe                      any           `json:"classe,omitempty"`
	OrgaoJulgador               any           `json:"orgao_julgador,omitempty"`
	DataAjuizamento             any           `json:"data_ajuizamento,omitempty"`
	TotalMovimentacoes          int           `json:"total_movimentacoes,omitempty"`
	UltimaMovimentacao          *Movimentacao `json:"ultima_movimentacao,omitempty"`
	DiasDesdeUltimaMovimentacao *int          `json:"dias_desde_ultima_movimentacao,omitempty"`
	Avisos                      []string      `json:"avisos,omitempty"`
	Erro                        string        `json:"erro,omitempty"`
}

func nomeDe(valor any) any {
	if mapa, ok := valor.(map[string]any); ok {
		return mapa["nome"]
	}
	return valor
}

// ResumirAndamento resume uma Consulta: onde está, última movimentação
// e há quantos dias não se move na base. agora zero usa o relógio atual.
func ResumirAndamento(consulta *Consulta, agora time.Time) Resumo {
	if !consulta.OK {
		return Resumo{OK: false, Erro: consulta.Erro,
			NumeroFormatado: consulta.NumeroFormatado}
	}
	if len(consulta.Processos) == 0 {
		return Resumo{OK: true, Encontrado: false,
			NumeroFormatado: consulta.NumeroFormatado,
			Avisos:          consulta.Avisos}
	}
	processo := consulta.Processos[0]
	resumo := Resumo{
		OK: true, Encontrado: true,
		NumeroFormatado:    consulta.NumeroFormatado,
		Tribunal:           processo.Tribunal,
		Grau:               processo.Grau,
		Classe:             nomeDe(processo.Classe),
		OrgaoJulgador:      nomeDe(processo.OrgaoJulgador),
		DataAjuizamento:    processo.DataAjuizamento,
		TotalMovimentacoes: processo.TotalMovimentacoes,
		UltimaMovimentacao: processo.UltimaMovimentacao,
		Avisos:             consulta.Avisos,
	}
	if processo.UltimaMovimentacao != nil {
		if texto, ok := processo.UltimaMovimentacao.DataHora.(string); ok {
			if dataUltima, err := time.Parse(time.RFC3339, texto); err == nil {
				if agora.IsZero() {
					agora = time.Now()
				}
				dias := int(agora.Sub(dataUltima).Hours() / 24)
				if dias < 0 {
					dias = 0
				}
				resumo.DiasDesdeUltimaMovimentacao = &dias
			}
		}
	}
	return resumo
}

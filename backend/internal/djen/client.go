// Package djen é o cliente da API pública do Diário de Justiça
// Eletrônico Nacional (DJEN/Comunica PJe, CNJ): publicações e
// intimações por número de processo, sem autenticação.
//
// Cuidados:
//   - Só leitura de dado público; nunca confirma leitura/intimação
//     (isso tem efeito jurídico e exige login do destinatário).
//   - Parser tolerante: o schema oficial pode variar de nome de
//     campo; aceitamos as variantes conhecidas e ignoramos o resto
//     (destinatários/partes/OAB não são nem lidos aqui).
//   - Cache em memória, timeout curto e teto de itens: a fonte é
//     pública e compartilhada, uso abusivo gera bloqueio.
package djen

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	BaseURLPadrao = "https://comunicaapi.pje.jus.br/api/v1/comunicacao"
	UserAgent     = "portal-processos/0.1.0"
	maxItens      = 50
	maxCorpo      = 2 << 20 // 2 MiB: resposta maior é anomalia
)

// Publicacao é o mínimo útil da comunicação, sem destinatários.
type Publicacao struct {
	DataDisponibilizacao string `json:"data_disponibilizacao,omitempty"`
	Tribunal             string `json:"tribunal,omitempty"`
	Orgao                string `json:"orgao,omitempty"`
	Tipo                 string `json:"tipo,omitempty"`
	NumeroProcesso       string `json:"numero_processo,omitempty"`
	Texto                string `json:"texto,omitempty"`
	Link                 string `json:"link,omitempty"`
}

// Resultado da consulta. Status: ok | nao_encontrado | erro | desligado.
type Resultado struct {
	OK          bool         `json:"ok"`
	Status      string       `json:"status"`
	Publicacoes []Publicacao `json:"publicacoes,omitempty"`
}

// Opcoes configura o Cliente. Zero usa padrões.
type Opcoes struct {
	BaseURL  string        // padrão: env DJEN_URL ou BaseURLPadrao
	Timeout  time.Duration // padrão: 10s
	CacheTTL time.Duration // padrão: 1h; negativo desliga
	HTTP     *http.Client  // injetável para testes
}

// Cliente seguro para concorrência.
type Cliente struct {
	baseURL  string
	timeout  time.Duration
	cacheTTL time.Duration
	http     *http.Client

	mu    sync.Mutex
	cache map[string]entrada
}

type entrada struct {
	quando    time.Time
	resultado *Resultado
}

// Novo cria o cliente; DJEN_DESLIGADO=1 devolve nil (fonte desligada).
func Novo(op Opcoes) *Cliente {
	if os.Getenv("DJEN_DESLIGADO") == "1" {
		return nil
	}
	c := &Cliente{
		baseURL:  op.BaseURL,
		timeout:  op.Timeout,
		cacheTTL: op.CacheTTL,
		http:     op.HTTP,
		cache:    map[string]entrada{},
	}
	if c.baseURL == "" {
		c.baseURL = os.Getenv("DJEN_URL")
	}
	if c.baseURL == "" {
		c.baseURL = BaseURLPadrao
	}
	if c.timeout <= 0 {
		c.timeout = 10 * time.Second
	}
	if c.cacheTTL == 0 {
		c.cacheTTL = time.Hour
	}
	if c.http == nil {
		c.http = &http.Client{}
	}
	return c
}

func soDigitos(v string) string {
	var b strings.Builder
	for _, r := range v {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Consultar busca publicações do número exato. Falha vira Status
// "erro" (degradação graciosa), nunca derruba o portal.
func (c *Cliente) Consultar(ctx context.Context, numero string) *Resultado {
	digitos := soDigitos(numero)
	if len(digitos) != 20 {
		return &Resultado{Status: "erro"}
	}
	if c.cacheTTL > 0 {
		c.mu.Lock()
		if e, ok := c.cache[digitos]; ok && time.Since(e.quando) < c.cacheTTL {
			c.mu.Unlock()
			return e.resultado
		}
		c.mu.Unlock()
	}
	resultado := c.buscar(ctx, digitos)
	if c.cacheTTL > 0 && resultado.Status != "erro" {
		c.mu.Lock()
		if len(c.cache) > 5000 { // expurgo simples, sem teto infinito
			c.cache = map[string]entrada{}
		}
		c.cache[digitos] = entrada{quando: time.Now(), resultado: resultado}
		c.mu.Unlock()
	}
	return resultado
}

func (c *Cliente) buscar(ctx context.Context, digitos string) *Resultado {
	ctx, cancelar := context.WithTimeout(ctx, c.timeout)
	defer cancelar()
	consulta := url.Values{
		"numeroProcesso": {digitos},
		"itensPorPagina": {"100"},
		"pagina":         {"1"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+"?"+consulta.Encode(), nil)
	if err != nil {
		return &Resultado{Status: "erro"}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return &Resultado{Status: "erro"}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &Resultado{Status: "erro"}
	}
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, maxCorpo))
	if err != nil {
		return &Resultado{Status: "erro"}
	}
	itens, ok := extrairItens(corpo)
	if !ok {
		return &Resultado{Status: "erro"}
	}
	publicacoes := []Publicacao{}
	for _, item := range itens {
		pub := converter(item)
		// Só o número exato: busca textual da fonte pode trazer vizinho.
		if soDigitos(pub.NumeroProcesso) != digitos {
			continue
		}
		publicacoes = append(publicacoes, pub)
		if len(publicacoes) >= maxItens {
			break
		}
	}
	sort.SliceStable(publicacoes, func(i, j int) bool {
		return publicacoes[i].DataDisponibilizacao > publicacoes[j].DataDisponibilizacao
	})
	if len(publicacoes) == 0 {
		return &Resultado{OK: true, Status: "nao_encontrado"}
	}
	return &Resultado{OK: true, Status: "ok", Publicacoes: publicacoes}
}

// extrairItens aceita lista pura ou envelope {items|itens|data:[...]}.
func extrairItens(corpo []byte) ([]map[string]any, bool) {
	var lista []map[string]any
	if json.Unmarshal(corpo, &lista) == nil {
		return lista, true
	}
	var envelope map[string]json.RawMessage
	if json.Unmarshal(corpo, &envelope) != nil {
		return nil, false
	}
	for _, chave := range []string{"items", "itens", "data", "comunicacoes"} {
		if bruto, existe := envelope[chave]; existe {
			if json.Unmarshal(bruto, &lista) == nil {
				return lista, true
			}
		}
	}
	return nil, false
}

func campo(item map[string]any, nomes ...string) string {
	for _, nome := range nomes {
		switch v := item[nome].(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				return v
			}
		case float64:
			return strconv.FormatInt(int64(v), 10)
		case map[string]any:
			for _, sub := range []string{"nome", "descricao", "sigla"} {
				if s, ok := v[sub].(string); ok && s != "" {
					return s
				}
			}
		}
	}
	return ""
}

func converter(item map[string]any) Publicacao {
	return Publicacao{
		DataDisponibilizacao: campo(item, "data_disponibilizacao",
			"dataDisponibilizacao", "dataDisponibilizacaoInicio"),
		Tribunal: campo(item, "siglaTribunal", "tribunal", "sigla_tribunal"),
		Orgao:    campo(item, "nomeOrgao", "orgao", "nome_orgao"),
		Tipo: campo(item, "tipoComunicacao", "tipo_comunicacao",
			"tipoDocumento", "tipo_documento"),
		NumeroProcesso: campo(item, "numero_processo", "numeroProcesso",
			"numeroprocessocommascara", "numeroProcessoComMascara"),
		Texto: campo(item, "texto", "teor", "conteudo"),
		Link:  campo(item, "link", "url", "linkCertidao"),
	}
}

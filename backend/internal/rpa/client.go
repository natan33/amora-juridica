// Package rpa é o cliente do serviço RPA Python (SeleniumBase) que
// consulta portais jurídicos públicos sem login. É opcional: sem
// RPA_URL configurada, o portal funciona só com DataJud + TJBA HTTP.
// Falha do RPA nunca derruba a resposta — vira status "erro" na fonte.
package rpa

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Movimentacao espelha o contrato JSON do RPA (modelos.py).
type Movimentacao struct {
	DataHora string `json:"data_hora"`
	Nome     string `json:"nome"`
}

// Resultado espelha o Resultado do RPA Python.
type Resultado struct {
	OK                 bool           `json:"ok"`
	Status             string         `json:"status"`
	Fonte              string         `json:"fonte"`
	NumeroFormatado    string         `json:"numero_formatado"`
	URLConsulta        string         `json:"url_consulta"`
	TotalMovimentacoes int            `json:"total_movimentacoes"`
	UltimaMovimentacao *Movimentacao  `json:"ultima_movimentacao,omitempty"`
	Movimentacoes      []Movimentacao `json:"movimentacoes"`
	Avisos             []string       `json:"avisos,omitempty"`
	Erro               string         `json:"erro,omitempty"`
}

// Cliente chama o serviço RPA ao lado (localhost/rede interna).
type Cliente struct {
	base    string
	timeout time.Duration
	http    *http.Client
}

// Novo cria o cliente a partir de RPA_URL (ex.: http://127.0.0.1:8090).
// Sem a variável, devolve nil: RPA desligado, portal segue sem ele.
func Novo() *Cliente {
	base := strings.TrimRight(os.Getenv("RPA_URL"), "/")
	if base == "" {
		return nil
	}
	return &Cliente{base: base, timeout: 20 * time.Second,
		http: &http.Client{Timeout: 20 * time.Second}}
}

// NovoComBase é para testes e configuração explícita.
func NovoComBase(base string, timeout time.Duration) *Cliente {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	return &Cliente{base: strings.TrimRight(base, "/"), timeout: timeout,
		http: &http.Client{Timeout: timeout}}
}

// Consultar pede a consulta pública ao RPA. Nunca devolve erro Go:
// qualquer falha vira Resultado{Status: "erro"} para a API degradar.
func (c *Cliente) Consultar(ctx context.Context, numero, portal string) *Resultado {
	erro := func(msg string) *Resultado {
		return &Resultado{OK: false, Status: "erro",
			Fonte: "RPA (consulta pública)", Erro: msg,
			Movimentacoes: []Movimentacao{}}
	}
	if c == nil {
		return erro("RPA não configurado.")
	}
	ctx, cancelar := context.WithTimeout(ctx, c.timeout)
	defer cancelar()
	endereco := c.base + "/consultar?numero=" + url.QueryEscape(numero) +
		"&portal=" + url.QueryEscape(portal)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return erro("Endereço do RPA inválido.")
	}
	if token := os.Getenv("RPA_TOKEN"); token != "" {
		req.Header.Set("X-RPA-Token", token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return erro("Serviço RPA não respondeu; consulta seguiu sem ele.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return erro(fmt.Sprintf("Serviço RPA respondeu HTTP %d.", resp.StatusCode))
	}
	var resultado Resultado
	decodificador := json.NewDecoder(io.LimitReader(resp.Body, 2<<20))
	if err := decodificador.Decode(&resultado); err != nil {
		return erro("Resposta do RPA ilegível; consulta seguiu sem ele.")
	}
	if resultado.Movimentacoes == nil {
		resultado.Movimentacoes = []Movimentacao{}
	}
	return &resultado
}

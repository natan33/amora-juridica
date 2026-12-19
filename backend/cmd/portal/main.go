// Portal de consulta processual: API Go + front React (build estático).
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"portal-processos/backend/internal/api"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	servidor := &http.Server{
		Addr:              ":" + porta,
		Handler:           api.Novo().Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      70 * time.Second, // handler de processo pode levar ~50s
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		fmt.Fprintf(os.Stderr, "portal-processos ouvindo em :%s\n", porta)
		if err := servidor.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	}()
	sinal := make(chan os.Signal, 1)
	signal.Notify(sinal, os.Interrupt, syscall.SIGTERM)
	<-sinal
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	_ = servidor.Shutdown(ctx)
}

package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/config"
	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/httpapi"
	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/repository"
	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("abrindo conexao com banco: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("validando conexao com banco: %v", err)
	}

	repo := repository.NewPostgresRepository(db)
	svc := service.NewAccountService(repo)
	handler := httpapi.NewServer(cfg, svc)

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("servidor ouvindo em %s", cfg.HTTPAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("iniciando servidor: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("erro ao desligar servidor: %v", err)
	}
}

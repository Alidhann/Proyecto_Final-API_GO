package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"recetas-api/internal/config"
	"recetas-api/internal/httpapi"
	"recetas-api/internal/repository"
	"recetas-api/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	startupContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := pgxpool.New(startupContext, cfg.DatabaseURL)
	if err != nil {
		cancel()
		log.Fatalf("crear pool de PostgreSQL: %v", err)
	}
	if err := pool.Ping(startupContext); err != nil {
		cancel()
		pool.Close()
		log.Fatalf("conectar con PostgreSQL: %v", err)
	}
	cancel()
	defer pool.Close()

	repo := repository.NuevoRecetaRepoPG(pool)
	servicio := service.NuevoRecetaService(repo)
	router := httpapi.NuevoEnrutador(servicio, cfg.AllowedOrigins)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("API escuchando en el puerto %d", cfg.Port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("iniciar servidor HTTP: %v", err)
	}
}

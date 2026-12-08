package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"recetas-api/internal/httpapi"
	"recetas-api/internal/repository"
	"recetas-api/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL es obligatorio")
	}

	startupContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := pgxpool.New(startupContext, databaseURL)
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
	router := httpapi.NuevoEnrutador(servicio)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("API escuchando en el puerto %s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("iniciar servidor HTTP: %v", err)
	}
}

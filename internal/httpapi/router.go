package httpapi

import (
	"net/http"
	"time"

	"recetas-api/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NuevoEnrutador(servicio *service.RecetaService, origenesPermitidos []string) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middlewareRequestID)
	router.Use(middlewareCORS(origenesPermitidos))
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middlewareRateLimit(60, time.Minute, 10))
	router.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		responderError(w, http.StatusNotFound, "no_encontrado", "La ruta no existe")
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		responderError(w, http.StatusMethodNotAllowed, "metodo_no_permitido", "El método no está permitido en esta ruta")
	})

	handler := &recetasHandler{servicio: servicio}
	router.Get("/salud", handler.salud)
	router.Get("/api/recetas", handler.listar)
	router.Get("/api/recetas/{id}", handler.obtener)
	router.Get("/api/recetas/{id}/similares", handler.obtenerSimilares)
	return router
}

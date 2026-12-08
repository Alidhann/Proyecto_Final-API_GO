package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"recetas-api/internal/domain"
)

type cuerpoError struct {
	Codigo  string `json:"codigo"`
	Mensaje string `json:"mensaje"`
}

type sobreError struct {
	Error cuerpoError `json:"error"`
}

func responderJSON(w http.ResponseWriter, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		log.Printf("escribir respuesta JSON: %v", err)
	}
}

func responderError(w http.ResponseWriter, estado int, codigo, mensaje string) {
	responderJSON(w, estado, sobreError{Error: cuerpoError{Codigo: codigo, Mensaje: mensaje}})
}

func responderErrorServicio(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrNoEncontrado) {
		responderError(w, http.StatusNotFound, "no_encontrado", "No se encontró la receta")
		return
	}

	var parametro *domain.ErrParametro
	if errors.As(err, &parametro) {
		responderError(w, http.StatusBadRequest, "parametro_invalido", parametro.Error())
		return
	}

	log.Printf("error interno del servicio: %v", err)
	responderError(w, http.StatusInternalServerError, "interno", "Error interno del servidor")
}

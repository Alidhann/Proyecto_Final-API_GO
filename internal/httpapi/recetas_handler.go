package httpapi

import (
	"net/http"
	"strconv"

	"recetas-api/internal/domain"
	"recetas-api/internal/service"

	"github.com/go-chi/chi/v5"
)

type recetasHandler struct {
	servicio *service.RecetaService
}

type respuestaLista struct {
	Results []domain.RecetaResumen `json:"results"`
	Total   int64                  `json:"total"`
	Pagina  int                    `json:"pagina"`
	Limite  int                    `json:"limite"`
}

type respuestaSalud struct {
	Estado string `json:"estado"`
	BD     string `json:"bd"`
}

func (h *recetasHandler) salud(w http.ResponseWriter, r *http.Request) {
	if err := h.servicio.Salud(r.Context()); err != nil {
		responderError(w, http.StatusServiceUnavailable, "interno", "La base de datos no está disponible")
		return
	}
	responderJSON(w, http.StatusOK, respuestaSalud{Estado: "ok", BD: "ok"})
}

func (h *recetasHandler) listar(w http.ResponseWriter, r *http.Request) {
	parametros := r.URL.Query()
	filtro := domain.FiltroListadoPorDefecto()
	filtro.Busqueda = parametros.Get("q")

	for _, parametro := range []struct {
		nombre  string
		destino *int
	}{
		{nombre: "pagina", destino: &filtro.Pagina},
		{nombre: "limite", destino: &filtro.Limite},
	} {
		valor := parametros.Get(parametro.nombre)
		if valor == "" {
			continue
		}
		numero, err := strconv.Atoi(valor)
		if err != nil {
			responderError(w, http.StatusBadRequest, "parametro_invalido", `El parámetro "`+parametro.nombre+`" debe ser un entero`)
			return
		}
		*parametro.destino = numero
	}

	recetas, total, err := h.servicio.Listar(r.Context(), filtro)
	if err != nil {
		responderErrorServicio(w, err)
		return
	}
	responderJSON(w, http.StatusOK, respuestaLista{
		Results: recetas,
		Total:   total,
		Pagina:  filtro.Pagina,
		Limite:  filtro.Limite,
	})
}

func (h *recetasHandler) obtener(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	receta, err := h.servicio.Obtener(r.Context(), id)
	if err != nil {
		responderErrorServicio(w, err)
		return
	}
	responderJSON(w, http.StatusOK, receta)
}

func (h *recetasHandler) obtenerSimilares(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	recetas, err := h.servicio.ObtenerSimilares(r.Context(), id)
	if err != nil {
		responderErrorServicio(w, err)
		return
	}
	responderJSON(w, http.StatusOK, recetas)
}

func leerID(w http.ResponseWriter, r *http.Request) (int32, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 32)
	if err != nil || id < 1 {
		responderError(w, http.StatusBadRequest, "parametro_invalido", "El parámetro \"id\" debe ser un entero positivo")
		return 0, false
	}
	return int32(id), true
}

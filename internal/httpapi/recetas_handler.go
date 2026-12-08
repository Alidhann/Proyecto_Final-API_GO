package httpapi

import (
	"net/http"
	"strconv"

	"recetas-api/internal/domain"
	"recetas-api/internal/service"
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

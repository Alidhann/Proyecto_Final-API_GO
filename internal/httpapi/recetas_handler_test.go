package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"recetas-api/internal/domain"
	"recetas-api/internal/service"
)

type fakeRecetaRepo struct {
	filtro   domain.FiltroListado
	llamadas int
}

func (f *fakeRecetaRepo) Listar(_ context.Context, filtro domain.FiltroListado) ([]domain.RecetaResumen, int64, error) {
	f.filtro = filtro
	f.llamadas++
	imagen := "https://recetas.invalid/sopa.jpg"
	return []domain.RecetaResumen{{ID: 7, Titulo: "Sopa", Imagen: &imagen}}, 1, nil
}

func (f *fakeRecetaRepo) Ping(context.Context) error {
	return nil
}

func TestListarUsaValoresPredeterminadosYDevuelveFormatoAndroid(t *testing.T) {
	repo := &fakeRecetaRepo{}
	router := NuevoEnrutador(service.NuevoRecetaService(repo))
	request := httptest.NewRequest(http.MethodGet, "/api/recetas", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if repo.filtro.Pagina != 0 || repo.filtro.Limite != 10 {
		t.Fatalf("filter = %+v, want page 0 and limit 10", repo.filtro)
	}

	var body respuestaLista
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Total != 1 || len(body.Results) != 1 || body.Results[0].Titulo != "Sopa" {
		t.Fatalf("unexpected response body: %+v", body)
	}
	if response.Header().Get("X-Request-ID") == "" {
		t.Error("response is missing X-Request-ID")
	}
}

func TestListarPasaBusquedaYPaginacionAlServicio(t *testing.T) {
	repo := &fakeRecetaRepo{}
	router := NuevoEnrutador(service.NuevoRecetaService(repo))
	request := httptest.NewRequest(http.MethodGet, "/api/recetas?q=%20sopa%20&pagina=2&limite=5", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if repo.filtro.Busqueda != "sopa" || repo.filtro.Pagina != 2 || repo.filtro.Limite != 5 {
		t.Fatalf("filter = %+v, want normalized query and requested page/limit", repo.filtro)
	}
}

func TestListarRechazaPaginaNegativaAntesDelRepositorio(t *testing.T) {
	repo := &fakeRecetaRepo{}
	router := NuevoEnrutador(service.NuevoRecetaService(repo))
	request := httptest.NewRequest(http.MethodGet, "/api/recetas?pagina=-1", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if repo.llamadas != 0 {
		t.Fatal("repository should not be called for invalid pagination")
	}
}

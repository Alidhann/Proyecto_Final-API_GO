package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"recetas-api/internal/domain"
	"recetas-api/internal/service"
)

type fakeRecetaRepo struct {
	filtro    domain.FiltroListado
	llamadas  int
	receta    domain.Receta
	similares []domain.RecetaResumen
}

func (f *fakeRecetaRepo) Listar(_ context.Context, filtro domain.FiltroListado) ([]domain.RecetaResumen, int64, error) {
	f.filtro = filtro
	f.llamadas++
	imagen := "https://recetas.invalid/sopa.jpg"
	return []domain.RecetaResumen{{ID: 7, Titulo: "Sopa", Imagen: &imagen}}, 1, nil
}

func (f *fakeRecetaRepo) Obtener(_ context.Context, id int32) (domain.Receta, error) {
	if id != f.receta.ID {
		return domain.Receta{}, domain.ErrNoEncontrado
	}
	return f.receta, nil
}

func (f *fakeRecetaRepo) ObtenerSimilares(_ context.Context, id int32) ([]domain.RecetaResumen, error) {
	if id != f.receta.ID {
		return nil, domain.ErrNoEncontrado
	}
	return f.similares, nil
}

func (f *fakeRecetaRepo) Ping(context.Context) error {
	return nil
}

func nuevoFakeRecetaRepo() *fakeRecetaRepo {
	return &fakeRecetaRepo{
		receta: domain.Receta{
			ID:        7,
			Titulo:    "Sopa",
			Categoria: "comida",
			Creado:    time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
			Ingredientes: []domain.Ingrediente{
				{Original: "2 zanahorias"},
			},
			InstruccionesAnalizadas: []domain.GrupoInstrucciones{
				{Pasos: []domain.Paso{{Numero: 1, Paso: "Cortar las verduras"}}},
			},
		},
		similares: []domain.RecetaResumen{{ID: 8, Titulo: "Crema de calabaza"}},
	}
}

func TestListarUsaValoresPredeterminadosYDevuelveFormatoAndroid(t *testing.T) {
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)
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
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)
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
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)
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

func TestObtenerDevuelveDetalleY404ParaIDInexistente(t *testing.T) {
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)

	okResponse := httptest.NewRecorder()
	router.ServeHTTP(okResponse, httptest.NewRequest(http.MethodGet, "/api/recetas/7", nil))
	if okResponse.Code != http.StatusOK {
		t.Fatalf("detail status = %d, want %d: %s", okResponse.Code, http.StatusOK, okResponse.Body.String())
	}
	var detalle domain.Receta
	if err := json.Unmarshal(okResponse.Body.Bytes(), &detalle); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if detalle.ID != 7 || len(detalle.Ingredientes) != 1 || len(detalle.InstruccionesAnalizadas) != 1 {
		t.Fatalf("unexpected detail: %+v", detalle)
	}

	notFoundResponse := httptest.NewRecorder()
	router.ServeHTTP(notFoundResponse, httptest.NewRequest(http.MethodGet, "/api/recetas/99", nil))
	if notFoundResponse.Code != http.StatusNotFound {
		t.Fatalf("missing recipe status = %d, want %d", notFoundResponse.Code, http.StatusNotFound)
	}
	if !strings.Contains(notFoundResponse.Body.String(), `"codigo":"no_encontrado"`) {
		t.Fatalf("missing recipe response has wrong error format: %s", notFoundResponse.Body.String())
	}
}

func TestEndpointsDeDetalleYSimilaresValidanIDYExistencia(t *testing.T) {
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)

	for _, ruta := range []string{"/api/recetas/abc", "/api/recetas/abc/similares"} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, ruta, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s status = %d, want %d", ruta, response.Code, http.StatusBadRequest)
		}
		if !strings.Contains(response.Body.String(), `"codigo":"parametro_invalido"`) {
			t.Errorf("%s returned unexpected error: %s", ruta, response.Body.String())
		}
	}

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/recetas/99/similares", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing similar-recipe source status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestObtenerSimilaresDevuelveArreglo(t *testing.T) {
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/recetas/7/similares", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var similares []domain.RecetaResumen
	if err := json.Unmarshal(response.Body.Bytes(), &similares); err != nil {
		t.Fatalf("decode similar recipes: %v", err)
	}
	if len(similares) != 1 || similares[0].ID != 8 {
		t.Fatalf("unexpected similar recipes: %+v", similares)
	}
}

func TestCORSPermiteOrigenConfiguradoYBloqueaPreflightAjeno(t *testing.T) {
	router := NuevoEnrutador(service.NuevoRecetaService(nuevoFakeRecetaRepo()), []string{"https://cliente.example"})

	respuestaGET := httptest.NewRecorder()
	requestGET := httptest.NewRequest(http.MethodGet, "/api/recetas", nil)
	requestGET.Header.Set("Origin", "https://cliente.example")
	router.ServeHTTP(respuestaGET, requestGET)
	if respuestaGET.Code != http.StatusOK ||
		respuestaGET.Header().Get("Access-Control-Allow-Origin") != "https://cliente.example" {
		t.Fatalf("allowed GET status/header = %d/%q", respuestaGET.Code, respuestaGET.Header().Get("Access-Control-Allow-Origin"))
	}

	permitido := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodOptions, "/api/recetas", nil)
	request.Header.Set("Origin", "https://cliente.example")
	request.Header.Set("Access-Control-Request-Method", "GET")
	router.ServeHTTP(permitido, request)
	if permitido.Code != http.StatusNoContent {
		t.Fatalf("allowed preflight status = %d, want %d", permitido.Code, http.StatusNoContent)
	}
	if permitido.Header().Get("Access-Control-Allow-Origin") != "https://cliente.example" {
		t.Fatalf("allowed origin header = %q", permitido.Header().Get("Access-Control-Allow-Origin"))
	}

	bloqueado := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodOptions, "/api/recetas", nil)
	request.Header.Set("Origin", "https://otro.example")
	router.ServeHTTP(bloqueado, request)
	if bloqueado.Code != http.StatusForbidden {
		t.Fatalf("disallowed preflight status = %d, want %d", bloqueado.Code, http.StatusForbidden)
	}
	if !strings.Contains(bloqueado.Body.String(), `"codigo":"origen_no_permitido"`) {
		t.Fatalf("unexpected CORS error: %s", bloqueado.Body.String())
	}
}

func TestMetodoDeEscrituraNoEstaHabilitado(t *testing.T) {
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/recetas", nil))

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if !strings.Contains(response.Body.String(), `"codigo":"metodo_no_permitido"`) {
		t.Fatalf("wrong error response: %s", response.Body.String())
	}
}

func TestRateLimiterAplicaLimitePorIPYResponde429(t *testing.T) {
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)

	for requestNumber := 1; requestNumber <= 11; requestNumber++ {
		request := httptest.NewRequest(http.MethodGet, "/api/recetas", nil)
		request.RemoteAddr = "192.0.2.10:12345"
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)

		if requestNumber <= 10 && response.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want %d", requestNumber, response.Code, http.StatusOK)
		}
		if requestNumber == 11 {
			if response.Code != http.StatusTooManyRequests {
				t.Fatalf("request %d status = %d, want %d", requestNumber, response.Code, http.StatusTooManyRequests)
			}
			if !strings.Contains(response.Body.String(), `"codigo":"limite_excedido"`) {
				t.Fatalf("unexpected rate-limit error: %s", response.Body.String())
			}
			if response.Header().Get("Retry-After") == "" {
				t.Fatal("rate-limit response is missing Retry-After")
			}
		}
	}
}

func TestRateLimiterMantieneCuotaSeparadaPorIP(t *testing.T) {
	repo := nuevoFakeRecetaRepo()
	router := NuevoEnrutador(service.NuevoRecetaService(repo), nil)

	for i := 0; i < 10; i++ {
		request := httptest.NewRequest(http.MethodGet, "/api/recetas", nil)
		request.RemoteAddr = "192.0.2.11:12345"
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("first IP request %d status = %d, want %d", i+1, response.Code, http.StatusOK)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/api/recetas", nil)
	request.RemoteAddr = "192.0.2.12:12345"
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("second IP status = %d, want %d", response.Code, http.StatusOK)
	}
}

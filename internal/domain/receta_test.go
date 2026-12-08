package domain

import (
	"strings"
	"testing"
)

func TestFiltroListadoValidaPaginacionYBusqueda(t *testing.T) {
	tests := []struct {
		name   string
		filtro FiltroListado
		valid  bool
	}{
		{
			name:   "defaults",
			filtro: FiltroListadoPorDefecto(),
			valid:  true,
		},
		{
			name:   "negative page",
			filtro: FiltroListado{Pagina: -1, Limite: 10},
		},
		{
			name:   "limit above maximum",
			filtro: FiltroListado{Pagina: 0, Limite: LimiteMaximo + 1},
		},
		{
			name:   "query longer than maximum",
			filtro: FiltroListado{Busqueda: strings.Repeat("a", MaxBusqueda+1), Pagina: 0, Limite: 10},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.filtro.Validar()
			if test.valid && err != nil {
				t.Fatalf("Validar() error = %v, want nil", err)
			}
			if !test.valid && err == nil {
				t.Fatal("Validar() error = nil, want an error")
			}
		})
	}
}

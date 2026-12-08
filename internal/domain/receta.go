package domain

import (
	"math"
	"strings"
	"unicode/utf8"
)

const (
	PaginaPredeterminada = 0
	LimitePredeterminado = 10
	LimiteMaximo         = 100
	MaxBusqueda          = 100
)

type RecetaResumen struct {
	ID     int32   `json:"id"`
	Titulo string  `json:"title"`
	Imagen *string `json:"image"`
}

type FiltroListado struct {
	Busqueda string
	Pagina   int
	Limite   int
}

func FiltroListadoPorDefecto() FiltroListado {
	return FiltroListado{
		Pagina: PaginaPredeterminada,
		Limite: LimitePredeterminado,
	}
}

func (f FiltroListado) Normalizar() FiltroListado {
	f.Busqueda = strings.TrimSpace(f.Busqueda)
	return f
}

func (f FiltroListado) Validar() error {
	if f.Pagina < 0 {
		return &ErrParametro{Parametro: "pagina", Motivo: "debe ser un entero mayor o igual a 0"}
	}
	if f.Limite < 1 || f.Limite > LimiteMaximo {
		return &ErrParametro{Parametro: "limite", Motivo: "debe estar entre 1 y 100"}
	}
	if int64(f.Pagina) > math.MaxInt64/int64(f.Limite) {
		return &ErrParametro{Parametro: "pagina", Motivo: "es demasiado grande"}
	}
	if utf8.RuneCountInString(f.Busqueda) > MaxBusqueda {
		return &ErrParametro{Parametro: "q", Motivo: "no puede pasar de 100 caracteres"}
	}
	return nil
}

func (f FiltroListado) Desplazamiento() int64 {
	return int64(f.Pagina) * int64(f.Limite)
}

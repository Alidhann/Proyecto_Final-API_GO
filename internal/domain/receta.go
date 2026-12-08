package domain

import (
	"math"
	"strings"
	"time"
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

type Receta struct {
	ID                      int32                `json:"id"`
	Titulo                  string               `json:"title"`
	Categoria               string               `json:"category"`
	Imagen                  *string              `json:"image"`
	Resumen                 *string              `json:"summary"`
	PuntuacionSalud         *float64             `json:"healthScore"`
	Porciones               *int32               `json:"servings"`
	TiempoPreparacionMin    *int32               `json:"readyInMinutes"`
	Ingredientes            []Ingrediente        `json:"extendedIngredients"`
	InstruccionesAnalizadas []GrupoInstrucciones `json:"analyzedInstructions"`
	Creado                  time.Time            `json:"createdAt"`
	Actualizado             time.Time            `json:"updatedAt"`
}

type Ingrediente struct {
	Original string `json:"original"`
}

type GrupoInstrucciones struct {
	Pasos []Paso `json:"steps"`
}

type Paso struct {
	Numero int32  `json:"number"`
	Paso   string `json:"step"`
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

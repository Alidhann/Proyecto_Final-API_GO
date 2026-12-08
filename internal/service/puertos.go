package service

import (
	"context"

	"recetas-api/internal/domain"
)

type RecetaRepositorio interface {
	Listar(context.Context, domain.FiltroListado) ([]domain.RecetaResumen, int64, error)
	Obtener(context.Context, int32) (domain.Receta, error)
	ObtenerSimilares(context.Context, int32) ([]domain.RecetaResumen, error)
	Ping(context.Context) error
}

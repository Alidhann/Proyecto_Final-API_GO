package service

import (
	"context"

	"recetas-api/internal/domain"
)

type RecetaRepositorio interface {
	Listar(context.Context, domain.FiltroListado) ([]domain.RecetaResumen, int64, error)
	Ping(context.Context) error
}

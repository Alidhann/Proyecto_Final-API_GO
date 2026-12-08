package service

import (
	"context"
	"time"

	"recetas-api/internal/domain"
)

type RecetaService struct {
	repo RecetaRepositorio
}

func NuevoRecetaService(repo RecetaRepositorio) *RecetaService {
	return &RecetaService{repo: repo}
}

func (s *RecetaService) Listar(ctx context.Context, filtro domain.FiltroListado) ([]domain.RecetaResumen, int64, error) {
	filtro = filtro.Normalizar()
	if err := filtro.Validar(); err != nil {
		return nil, 0, err
	}
	return s.repo.Listar(ctx, filtro)
}

func (s *RecetaService) Salud(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.repo.Ping(ctx)
}

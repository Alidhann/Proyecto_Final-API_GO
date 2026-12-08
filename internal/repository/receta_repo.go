package repository

import (
	"context"
	"fmt"
	"strings"

	"recetas-api/internal/domain"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RecetaRepoPG struct {
	pool *pgxpool.Pool
}

func NuevoRecetaRepoPG(pool *pgxpool.Pool) *RecetaRepoPG {
	return &RecetaRepoPG{pool: pool}
}

func (r *RecetaRepoPG) Listar(ctx context.Context, filtro domain.FiltroListado) ([]domain.RecetaResumen, int64, error) {
	const contar = `
		SELECT count(*)
		FROM recetas
		WHERE ($1 = '' OR title ILIKE $2 ESCAPE E'\\')
	`
	const listar = `
		SELECT id, title, image
		FROM recetas
		WHERE ($1 = '' OR title ILIKE $2 ESCAPE E'\\')
		ORDER BY id
		LIMIT $3 OFFSET $4
	`

	busqueda := filtro.Busqueda
	patron := "%" + escaparLike(busqueda) + "%"

	var total int64
	if err := r.pool.QueryRow(ctx, contar, busqueda, patron).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("contar recetas: %w", err)
	}

	filas, err := r.pool.Query(ctx, listar, busqueda, patron, filtro.Limite, filtro.Desplazamiento())
	if err != nil {
		return nil, 0, fmt.Errorf("listar recetas: %w", err)
	}
	defer filas.Close()

	recetas := make([]domain.RecetaResumen, 0, filtro.Limite)
	for filas.Next() {
		var receta domain.RecetaResumen
		var imagen pgtype.Text
		if err := filas.Scan(&receta.ID, &receta.Titulo, &imagen); err != nil {
			return nil, 0, fmt.Errorf("leer receta: %w", err)
		}
		if imagen.Valid {
			receta.Imagen = &imagen.String
		}
		recetas = append(recetas, receta)
	}
	if err := filas.Err(); err != nil {
		return nil, 0, fmt.Errorf("recorrer recetas: %w", err)
	}

	return recetas, total, nil
}

func (r *RecetaRepoPG) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func escaparLike(texto string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(texto)
}

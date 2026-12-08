package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"recetas-api/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const columnasReceta = `
	id, title, category, image, summary, health_score, servings,
	ready_in_minutes, created_at, updated_at
`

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

func (r *RecetaRepoPG) Obtener(ctx context.Context, id int32) (domain.Receta, error) {
	receta, err := escanearReceta(r.pool.QueryRow(ctx, "SELECT "+columnasReceta+" FROM recetas WHERE id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Receta{}, domain.ErrNoEncontrado
	}
	if err != nil {
		return domain.Receta{}, fmt.Errorf("obtener receta %d: %w", id, err)
	}

	receta.Ingredientes, err = r.obtenerIngredientes(ctx, id)
	if err != nil {
		return domain.Receta{}, err
	}
	receta.InstruccionesAnalizadas, err = r.obtenerInstrucciones(ctx, id)
	if err != nil {
		return domain.Receta{}, err
	}
	return receta, nil
}

func (r *RecetaRepoPG) ObtenerSimilares(ctx context.Context, id int32) ([]domain.RecetaResumen, error) {
	var existe bool
	if err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM recetas WHERE id = $1)", id).Scan(&existe); err != nil {
		return nil, fmt.Errorf("comprobar receta %d: %w", id, err)
	}
	if !existe {
		return nil, domain.ErrNoEncontrado
	}

	const consulta = `
		SELECT receta.id, receta.title, receta.image
		FROM recetas_similares AS similares
		JOIN recetas AS receta ON receta.id = similares.similar_receta_id
		WHERE similares.receta_id = $1
		ORDER BY similares.posicion
	`
	filas, err := r.pool.Query(ctx, consulta, id)
	if err != nil {
		return nil, fmt.Errorf("listar recetas similares a %d: %w", id, err)
	}
	defer filas.Close()

	recetas := make([]domain.RecetaResumen, 0)
	for filas.Next() {
		var receta domain.RecetaResumen
		var imagen pgtype.Text
		if err := filas.Scan(&receta.ID, &receta.Titulo, &imagen); err != nil {
			return nil, fmt.Errorf("leer receta similar: %w", err)
		}
		if imagen.Valid {
			receta.Imagen = &imagen.String
		}
		recetas = append(recetas, receta)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("recorrer recetas similares: %w", err)
	}
	return recetas, nil
}

func (r *RecetaRepoPG) obtenerIngredientes(ctx context.Context, id int32) ([]domain.Ingrediente, error) {
	filas, err := r.pool.Query(ctx,
		"SELECT original FROM receta_ingredientes WHERE receta_id = $1 ORDER BY posicion",
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("listar ingredientes de receta %d: %w", id, err)
	}
	defer filas.Close()

	ingredientes := make([]domain.Ingrediente, 0)
	for filas.Next() {
		var ingrediente domain.Ingrediente
		if err := filas.Scan(&ingrediente.Original); err != nil {
			return nil, fmt.Errorf("leer ingrediente de receta %d: %w", id, err)
		}
		ingredientes = append(ingredientes, ingrediente)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("recorrer ingredientes de receta %d: %w", id, err)
	}
	return ingredientes, nil
}

func (r *RecetaRepoPG) obtenerInstrucciones(ctx context.Context, id int32) ([]domain.GrupoInstrucciones, error) {
	const consulta = `
		SELECT grupos.grupo_numero, pasos.numero, pasos.step
		FROM receta_grupos_instrucciones AS grupos
		LEFT JOIN receta_pasos AS pasos
			ON pasos.receta_id = grupos.receta_id
			AND pasos.grupo_numero = grupos.grupo_numero
		WHERE grupos.receta_id = $1
		ORDER BY grupos.grupo_numero, pasos.numero
	`
	filas, err := r.pool.Query(ctx, consulta, id)
	if err != nil {
		return nil, fmt.Errorf("listar instrucciones de receta %d: %w", id, err)
	}
	defer filas.Close()

	instrucciones := make([]domain.GrupoInstrucciones, 0)
	var grupoActual int32
	for filas.Next() {
		var grupoNumero int32
		var pasoNumero pgtype.Int4
		var textoPaso pgtype.Text
		if err := filas.Scan(&grupoNumero, &pasoNumero, &textoPaso); err != nil {
			return nil, fmt.Errorf("leer instrucción de receta %d: %w", id, err)
		}
		if len(instrucciones) == 0 || grupoActual != grupoNumero {
			instrucciones = append(instrucciones, domain.GrupoInstrucciones{Pasos: make([]domain.Paso, 0)})
			grupoActual = grupoNumero
		}
		if pasoNumero.Valid && textoPaso.Valid {
			instrucciones[len(instrucciones)-1].Pasos = append(instrucciones[len(instrucciones)-1].Pasos, domain.Paso{
				Numero: pasoNumero.Int32,
				Paso:   textoPaso.String,
			})
		}
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("recorrer instrucciones de receta %d: %w", id, err)
	}
	return instrucciones, nil
}

func escanearReceta(fila pgx.Row) (domain.Receta, error) {
	var receta domain.Receta
	var imagen, resumen pgtype.Text
	var puntuacion pgtype.Numeric
	var porciones, tiempo pgtype.Int4
	err := fila.Scan(
		&receta.ID,
		&receta.Titulo,
		&receta.Categoria,
		&imagen,
		&resumen,
		&puntuacion,
		&porciones,
		&tiempo,
		&receta.Creado,
		&receta.Actualizado,
	)
	if err != nil {
		return domain.Receta{}, err
	}
	if imagen.Valid {
		receta.Imagen = &imagen.String
	}
	if resumen.Valid {
		receta.Resumen = &resumen.String
	}
	if puntuacion.Valid {
		valor, err := puntuacion.Float64Value()
		if err != nil {
			return domain.Receta{}, fmt.Errorf("convertir health_score de receta %d: %w", receta.ID, err)
		}
		receta.PuntuacionSalud = &valor.Float64
	}
	if porciones.Valid {
		receta.Porciones = &porciones.Int32
	}
	if tiempo.Valid {
		receta.TiempoPreparacionMin = &tiempo.Int32
	}
	receta.Creado = receta.Creado.UTC()
	receta.Actualizado = receta.Actualizado.UTC()
	return receta, nil
}

func escaparLike(texto string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(texto)
}

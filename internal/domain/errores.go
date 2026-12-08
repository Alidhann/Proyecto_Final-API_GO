package domain

import "fmt"

type ErrParametro struct {
	Parametro string
	Motivo    string
}

func (e *ErrParametro) Error() string {
	return fmt.Sprintf("parámetro %q inválido: %s", e.Parametro, e.Motivo)
}

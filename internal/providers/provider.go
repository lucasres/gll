package providers

import (
	"context"

	"github.com/lucasres/gll/internal/configs"
)

type Context interface {
	context.Context
	// Toda vez que precisar de métodos novos para as providers em geral, colocar aqui
	EnvReader() configs.EnvReader
}

type Provider interface {
	Close() error
}

type Factory interface {
	ID() string
	Create(ctx Context) (Provider, error)
}

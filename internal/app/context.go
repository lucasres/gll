package app

import (
	"context"
	"net/http"

	"github.com/lucasres/gw-llm/internal/configs"
)

type Context struct {
	context.Context
	Env configs.EnvReader
}

func NewContext(ctx context.Context, env configs.EnvReader) *Context {
	return &Context{
		Context: ctx,
		Env:     env,
	}
}

func FromRequest(r *http.Request) *Context {
	ctx, ok := r.Context().(*Context)
	if !ok {
		panic("application context not found in request")
	}

	return ctx
}

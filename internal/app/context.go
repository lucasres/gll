package app

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/lucasres/gll/internal/configs"
	"github.com/lucasres/gll/internal/providers"
)

type providerRegistry struct {
	mu        sync.Mutex
	providers map[string]providers.Provider
}

type Context struct {
	context.Context
	Env      configs.EnvReader
	registry *providerRegistry
}

func NewContext(parent context.Context, env configs.EnvReader) *Context {
	return &Context{
		Context: parent,
		Env:     env,
		registry: &providerRegistry{
			providers: make(map[string]providers.Provider),
		},
	}
}

func FromRequest(r *http.Request) *Context {
	ctx, ok := r.Context().(*Context)
	if !ok {
		panic("application context not found in request")
	}

	return ctx
}

func (c *Context) WithContext(parent context.Context) *Context {
	return &Context{
		Context:  parent,
		Env:      c.Env,
		registry: c.registry,
	}
}

func (c *Context) GetProvider(factory providers.Factory) (providers.Provider, error) {
	c.registry.mu.Lock()
	defer c.registry.mu.Unlock()

	id := factory.ID()

	if provider, ok := c.registry.providers[id]; ok {
		return provider, nil
	}

	provider, err := factory.Create(c)
	if err != nil {
		return nil, err
	}

	c.registry.providers[id] = provider

	return provider, nil
}

// O CTX do providers precisa desse método para que o AppContext seja uma interface válida para eles.
func (c *Context) EnvReader() configs.EnvReader {
	return c.Env
}

func FromProviderContext(ctx providers.Context) (*Context, error) {
	appCtx, ok := ctx.(*Context)
	if !ok {
		return nil, fmt.Errorf("provider context is not an app context")
	}

	return appCtx, nil
}

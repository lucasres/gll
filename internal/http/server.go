package http

import (
	"context"
	"net"
	"net/http"

	"github.com/lucasres/gll/internal/app"
	"github.com/lucasres/gll/internal/http/handlers"
)

func NewServer(ctx *app.Context, addr string) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handlers.Health)
	mux.HandleFunc("/v1/deepseek/", handlers.DeepSeek)

	return &http.Server{
		Addr: ":" + addr,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestCtx := app.NewContext(r.Context(), ctx.Env)

			mux.ServeHTTP(w, r.WithContext(requestCtx))
		}),
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}
}

package main

import (
	"context"
	"log"

	"github.com/lucasres/gw-llm/internal/app"
	"github.com/lucasres/gw-llm/internal/configs"
	"github.com/lucasres/gw-llm/internal/http"
)

func main() {
	env := configs.NewDotEnvReader(".env")

	if err := env.Load(); err != nil {
		log.Fatal(err)
	}

	ctx := app.NewContext(context.Background(), env)

	port, ok := env.Get("APP_PORT")
	if !ok {
		log.Fatal("port not defined")
	}

	server := http.NewServer(ctx, port)

	log.Printf("Starting LLM Gateway on %s", port)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

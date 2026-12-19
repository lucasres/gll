package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/lucasres/gw-llm/internal/app"
)

type HealthResponse struct {
	Status  string `json:"status"`
	AppName string `json:"appName"`
}

func Health(w http.ResponseWriter, r *http.Request) {
	ctx := app.FromRequest(r)

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(HealthResponse{
		Status:  "ok",
		AppName: getAppName(ctx),
	})
}

func getAppName(ctx *app.Context) string {
	name, _ := ctx.Env.Get("APP_NAME")
	return name
}

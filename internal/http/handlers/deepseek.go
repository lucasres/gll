package handlers

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/lucasres/gll/internal/app"
	"github.com/lucasres/gll/internal/providers/httpclient"
)

func DeepSeek(w http.ResponseWriter, r *http.Request) {
	ctx := app.FromRequest(r)

	secret, ok := ctx.Env.Get("DEEPSEEK_SECRET")
	if !ok || secret == "" {
		http.Error(w, "DeepSeek is not configured", http.StatusInternalServerError)
		return
	}

	baseURL, ok := ctx.Env.Get("DEEPSEEK_BASE_URL")
	if !ok || baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}

	provider, err := ctx.GetProvider(httpclient.NewFactory())
	if err != nil {
		http.Error(w, "HTTP client unavailable", http.StatusInternalServerError)
		return
	}

	client, ok := provider.(httpclient.Provider)
	if !ok {
		http.Error(w, "Invalid HTTP client provider", http.StatusInternalServerError)
		return
	}

	target, err := url.Parse(baseURL)
	if err != nil {
		http.Error(w, "Invalid DeepSeek URL", http.StatusInternalServerError)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/v1/deepseek")
	target.Path = strings.TrimRight(target.Path, "/") + path
	target.RawQuery = r.URL.RawQuery

	proxyRequest, err := http.NewRequestWithContext(
		r.Context(),
		r.Method,
		target.String(),
		r.Body,
	)
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	proxyRequest.Header = r.Header.Clone()
	proxyRequest.Header.Set("Authorization", "Bearer "+secret)
	proxyRequest.Host = target.Host

	response, err := client.Client().Do(proxyRequest)
	if err != nil {
		http.Error(w, "DeepSeek request failed", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	for key, values := range response.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, response.Body)
}

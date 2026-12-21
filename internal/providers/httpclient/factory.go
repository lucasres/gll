package httpclient

import (
	"net/http"
	"time"

	"github.com/lucasres/gll/internal/providers"
)

type factory struct{}

func NewFactory() providers.Factory {
	return &factory{}
}

func (f *factory) ID() string {
	return "http-client"
}

func (f *factory) Create(ctx providers.Context) (providers.Provider, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			MaxConnsPerHost:     100,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	return &provider{
		client: client,
	}, nil
}

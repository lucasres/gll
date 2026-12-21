package httpclient

import "net/http"

type Provider interface {
	Client() *http.Client
}

type provider struct {
	client *http.Client
}

func (p *provider) Client() *http.Client {
	return p.client
}

func (p *provider) Close() error {
	p.client.CloseIdleConnections()
	return nil
}

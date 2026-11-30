package observability

import (
	"context"
	"fmt"

	"github.com/matfagroup/otelkit"
)

type Config struct {
	ServiceName    string
	ServiceVersion string
	Environment    string
	Namespace      string
	OTLPEndpoint   string
	OTLPInsecure   bool
	SampleRatio    float64
}

type Provider struct {
	inner *otelkit.Provider
}

func New(ctx context.Context, cfg Config) (*Provider, error) {
	provider, err := otelkit.New(ctx, otelkit.Config{
		ServiceName:    cfg.ServiceName,
		ServiceVersion: cfg.ServiceVersion,
		Environment:    cfg.Environment,
		Namespace:      cfg.Namespace,
		OTLPEndpoint:   cfg.OTLPEndpoint,
		OTLPInsecure:   cfg.OTLPInsecure,
		SampleRatio:    cfg.SampleRatio,
	})
	if err != nil {
		return nil, fmt.Errorf("init otel provider: %w", err)
	}
	return &Provider{inner: provider}, nil
}

func (p *Provider) Shutdown(ctx context.Context) error {
	if p == nil || p.inner == nil {
		return nil
	}
	if err := p.inner.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown otel provider: %w", err)
	}
	return nil
}

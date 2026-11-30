package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/matfagroup/otelkit/logkit"
)

type namedCloser struct {
	name string
	fn   func(context.Context) error
}

type Lifecycle struct {
	mu      sync.Mutex
	closers []namedCloser
}

func NewLifecycle() *Lifecycle {
	return &Lifecycle{}
}

func (l *Lifecycle) Register(name string, fn func(context.Context) error) {
	if fn == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closers = append(l.closers, namedCloser{name: name, fn: fn})
}

func (l *Lifecycle) CloseAll(ctx context.Context) error {
	l.mu.Lock()
	items := make([]namedCloser, len(l.closers))
	copy(items, l.closers)
	l.closers = nil
	l.mu.Unlock()

	var errs []error
	for i := len(items) - 1; i >= 0; i-- {
		item := items[i]
		if err := item.fn(ctx); err != nil {
			logkit.Error(ctx, "failed to close resource", err,
				slog.String("resource", item.name),
				logkit.Component("system"),
			)
			errs = append(errs, fmt.Errorf("close %s: %w", item.name, err))
		}
		if ctx.Err() != nil && i > 0 {
			slog.WarnContext(ctx, "shutdown context expired; continuing resource cleanup",
				slog.String("last_resource", item.name),
				logkit.Component("system"),
			)
		}
	}
	return errors.Join(errs...)
}

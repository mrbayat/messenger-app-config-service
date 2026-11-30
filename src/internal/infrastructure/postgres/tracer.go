package postgres

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/matfagroup/otelkit/logkit"
	"github.com/matfagroup/otelkit/pgkit"
)

type multiTracer struct {
	tracers []pgx.QueryTracer
}

func newMultiTracer(tracers ...pgx.QueryTracer) pgx.QueryTracer {
	filtered := make([]pgx.QueryTracer, 0, len(tracers))
	for _, t := range tracers {
		if t != nil {
			filtered = append(filtered, t)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	if len(filtered) == 1 {
		return filtered[0]
	}
	return &multiTracer{tracers: filtered}
}

func (m *multiTracer) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	for _, t := range m.tracers {
		ctx = t.TraceQueryStart(ctx, conn, data)
	}
	return ctx
}

func (m *multiTracer) TraceQueryEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryEndData) {
	for _, t := range m.tracers {
		t.TraceQueryEnd(ctx, conn, data)
	}
}

type queryStartKey struct{}

type queryStartInfo struct {
	sql       string
	startedAt time.Time
	role      string
}

type observabilityTracer struct {
	role          string
	enableAll     bool
	slowThreshold time.Duration
}

func newObservabilityTracer(role string, enableAll bool, slowThreshold time.Duration) pgx.QueryTracer {
	if !enableAll && slowThreshold <= 0 {
		return nil
	}
	return &observabilityTracer{
		role:          role,
		enableAll:     enableAll,
		slowThreshold: slowThreshold,
	}
}

func (t *observabilityTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, queryStartKey{}, queryStartInfo{
		sql:       data.SQL,
		startedAt: time.Now(),
		role:      t.role,
	})
}

func (t *observabilityTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	info, _ := ctx.Value(queryStartKey{}).(queryStartInfo)
	var elapsed time.Duration
	if !info.startedAt.IsZero() {
		elapsed = time.Since(info.startedAt)
	}

	attrs := []any{
		logkit.Component("postgres"),
		slog.String("db.role", t.role),
		slog.Duration("duration", elapsed),
		slog.String("sql", info.sql),
	}
	if data.Err != nil {
		attrs = append(attrs, slog.String("error", data.Err.Error()))
	}

	switch {
	case t.enableAll:
		slog.DebugContext(ctx, "postgres query", attrs...)
	case t.slowThreshold > 0 && elapsed >= t.slowThreshold:
		slog.WarnContext(ctx, "postgres slow query", attrs...)
	}
}

func buildTracer(role string, q QueryConfig) pgx.QueryTracer {
	return newMultiTracer(
		pgkit.NewTracer(),
		newObservabilityTracer(role, q.EnableQueryLogging, q.LogSlowQueryDuration),
	)
}

package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/matfagroup/otelkit/logkit"
	"github.com/matfagroup/otelkit/pgkit"

	"app-config-service/internal/application/port"
)

var ErrDBClosed = errors.New("postgres: database closed")

type DB struct {
	cfg       Config
	primary   *pgxpool.Pool
	replica   *pgxpool.Pool
	stopStats context.CancelFunc
	closeOnce sync.Once
}

var (
	_ Executor            = (*DB)(nil)
	_ port.DatabaseHealth = (*DB)(nil)
)

func New(ctx context.Context, cfg Config) (*DB, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("postgres config: %w", err)
	}

	primary, err := buildPool(ctx, rolePrimary, cfg.Primary, cfg.PrimaryPool, cfg.ApplicationName, cfg.Query)
	if err != nil {
		return nil, err
	}

	replica, err := buildPool(ctx, roleReplica, cfg.Replica, cfg.ReplicaPool, cfg.ApplicationName, cfg.Query)
	if err != nil {
		primary.Close()
		return nil, err
	}

	if err := pgkit.RecordStats(primary); err != nil {
		primary.Close()
		replica.Close()
		return nil, fmt.Errorf("record primary pool stats: %w", err)
	}
	if err := pgkit.RecordStats(replica); err != nil {
		primary.Close()
		replica.Close()
		return nil, fmt.Errorf("record replica pool stats: %w", err)
	}

	db := &DB{
		cfg:     cfg,
		primary: primary,
		replica: replica,
	}

	if cfg.Query.EnablePoolStats {
		statsCtx, cancel := context.WithCancel(context.Background())
		db.stopStats = cancel
		go db.logPoolStatsLoop(statsCtx)
	}

	slog.InfoContext(ctx, "postgres primary/replica pools ready",
		slog.String("primary_host", cfg.Primary.Host),
		slog.Int("primary_port", cfg.Primary.Port),
		slog.String("replica_host", cfg.Replica.Host),
		slog.Int("replica_port", cfg.Replica.Port),
		slog.Int("primary_max_conns", int(cfg.PrimaryPool.MaxConns)),
		slog.Int("replica_max_conns", int(cfg.ReplicaPool.MaxConns)),
		logkit.Component("postgres"),
	)

	return db, nil
}

func (db *DB) Primary() *pgxpool.Pool { return db.primary }

func (db *DB) Replica() *pgxpool.Pool { return db.replica }

func (db *DB) Config() Config { return db.cfg }

func (db *DB) Stats() StatsSnapshot {
	return StatsSnapshot{
		Primary: snapshotPool("primary", db.primary),
		Replica: snapshotPool("replica", db.replica),
	}
}

func (db *DB) HealthCheck(ctx context.Context) error {
	return db.Ping(ctx)
}

func (db *DB) Ping(ctx context.Context) error {
	if db == nil || db.primary == nil || db.replica == nil {
		return ErrDBClosed
	}
	ctx, cancel := db.withQueryTimeout(ctx)
	defer cancel()

	if err := db.primary.Ping(ctx); err != nil {
		return fmt.Errorf("ping primary: %w", err)
	}
	if err := db.replica.Ping(ctx); err != nil {
		return fmt.Errorf("ping replica: %w", err)
	}
	return nil
}

func (db *DB) Close() error {
	if db == nil {
		return nil
	}
	db.closeOnce.Do(func() {
		if db.stopStats != nil {
			db.stopStats()
		}
		if db.primary != nil {
			db.primary.Close()
		}
		if db.replica != nil {
			db.replica.Close()
		}
		slog.Info("postgres pools closed", logkit.Component("postgres"))
	})
	return nil
}

func (db *DB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	ctx, cancel := db.withQueryTimeout(ctx)
	defer cancel()

	tag, err := db.primary.Exec(ctx, sql, args...)
	if err != nil {
		return tag, fmt.Errorf("primary exec: %w", err)
	}
	return tag, nil
}

func (db *DB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	ctx, cancel := db.withQueryTimeout(ctx)

	rows, err := db.replica.Query(ctx, sql, args...)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("replica query: %w", err)
	}
	return &cancellableRows{rows: rows, cancel: cancel}, nil
}

func (db *DB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	ctx, cancel := db.withQueryTimeout(ctx)
	return cancellableRow{row: db.replica.QueryRow(ctx, sql, args...), cancel: cancel}
}

func (db *DB) QueryRowPrimary(ctx context.Context, sql string, args ...any) pgx.Row {
	ctx, cancel := db.withQueryTimeout(ctx)
	return cancellableRow{row: db.primary.QueryRow(ctx, sql, args...), cancel: cancel}
}

func (db *DB) SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults {
	ctx, cancel := db.withQueryTimeout(ctx)
	br := db.primary.SendBatch(ctx, b)
	return &cancellableBatchResults{br: br, cancel: cancel}
}

func (db *DB) CopyFrom(ctx context.Context, table pgx.Identifier, cols []string, src pgx.CopyFromSource) (int64, error) {
	ctx, cancel := db.withQueryTimeout(ctx)
	defer cancel()

	n, err := db.primary.CopyFrom(ctx, table, cols, src)
	if err != nil {
		return 0, fmt.Errorf("primary copy from: %w", err)
	}
	return n, nil
}

func (db *DB) Begin(ctx context.Context) (pgx.Tx, error) {
	return db.BeginTx(ctx, pgx.TxOptions{})
}

func (db *DB) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	ctx, cancel := db.withTxTimeout(ctx)
	defer cancel()

	tx, err := db.primary.BeginTx(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	return tx, nil
}

func (db *DB) WithTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return db.WithTxOptions(ctx, pgx.TxOptions{}, fn)
}

func (db *DB) WithTxOptions(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context, tx pgx.Tx) error) (err error) {
	ctx, cancel := db.withTxTimeout(ctx)
	defer cancel()

	tx, beginErr := db.primary.BeginTx(ctx, opts)
	if beginErr != nil {
		return fmt.Errorf("begin tx: %w", beginErr)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.Background())
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback(context.Background())
		}
	}()

	if err = fn(ctx, tx); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (db *DB) withQueryTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return withTimeout(ctx, db.cfg.Query.DefaultQueryTimeout)
}

func (db *DB) withTxTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return withTimeout(ctx, db.cfg.Query.DefaultTransactionTimeout)
}

func withTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return ctx, func() {}
	}
	if deadline, ok := ctx.Deadline(); ok {
		if time.Until(deadline) <= timeout {
			return ctx, func() {}
		}
	}
	return context.WithTimeout(ctx, timeout)
}

func (db *DB) logPoolStatsLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s := db.Stats()
			slog.InfoContext(ctx, "postgres pool stats",
				slog.Int("primary_total", int(s.Primary.TotalConns)),
				slog.Int("primary_idle", int(s.Primary.IdleConns)),
				slog.Int("primary_acquired", int(s.Primary.AcquiredConns)),
				slog.Int("replica_total", int(s.Replica.TotalConns)),
				slog.Int("replica_idle", int(s.Replica.IdleConns)),
				slog.Int("replica_acquired", int(s.Replica.AcquiredConns)),
				logkit.Component("postgres"),
			)
		}
	}
}

type cancellableRows struct {
	rows   pgx.Rows
	cancel context.CancelFunc
	once   sync.Once
}

func (r *cancellableRows) Close() {
	r.rows.Close()
	r.once.Do(r.cancel)
}

func (r *cancellableRows) Err() error                    { return r.rows.Err() }
func (r *cancellableRows) CommandTag() pgconn.CommandTag { return r.rows.CommandTag() }
func (r *cancellableRows) FieldDescriptions() []pgconn.FieldDescription {
	return r.rows.FieldDescriptions()
}
func (r *cancellableRows) Next() bool             { return r.rows.Next() }
func (r *cancellableRows) Scan(dest ...any) error { return r.rows.Scan(dest...) }
func (r *cancellableRows) Values() ([]any, error) { return r.rows.Values() }
func (r *cancellableRows) RawValues() [][]byte    { return r.rows.RawValues() }
func (r *cancellableRows) Conn() *pgx.Conn        { return r.rows.Conn() }

type cancellableRow struct {
	row    pgx.Row
	cancel context.CancelFunc
}

func (r cancellableRow) Scan(dest ...any) error {
	defer r.cancel()
	return r.row.Scan(dest...)
}

type cancellableBatchResults struct {
	br     pgx.BatchResults
	cancel context.CancelFunc
	once   sync.Once
}

func (c *cancellableBatchResults) Exec() (pgconn.CommandTag, error) {
	return c.br.Exec()
}

func (c *cancellableBatchResults) Query() (pgx.Rows, error) {
	return c.br.Query()
}

func (c *cancellableBatchResults) QueryRow() pgx.Row {
	return c.br.QueryRow()
}

func (c *cancellableBatchResults) Close() error {
	err := c.br.Close()
	c.once.Do(c.cancel)
	return err
}

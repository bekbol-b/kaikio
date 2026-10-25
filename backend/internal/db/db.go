package db

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	var pool *pgxpool.Pool
	var err error

	for i := 0; i < 10; i++ {
		pool, err = pgxpool.New(ctx, dsn)
		if err == nil {
			pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			err = pool.Ping(pingCtx)
			cancel()
			if err == nil {
				return pool, nil
			}
			pool.Close()
		}
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("could not connect to postgres: %w", err)
}

// migrationLock is the pg_advisory_lock key that keeps two API processes
// (a deploy overlapping the old one, prod and a one-off run) from applying
// migrations at the same time. Any constant works; this is "kaikio".
const migrationLock = 0x6b61696b696f

// noTransaction as the first line of a migration runs it outside a transaction.
const noTransaction = "-- kaikio:no-transaction"

// RunMigrations applies every not-yet-applied .sql file in dir, in filename
// order, each in its own transaction, and records it with the SHA-256 of its
// text in schema_migrations. It refuses to start if an applied migration's
// file has changed since: the fix for a migration is a new migration
// (docs/database.md).
func RunMigrations(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	// pg_try_advisory_lock in a loop, not pg_advisory_lock: a session blocked
	// inside pg_advisory_lock is an open transaction, and CREATE INDEX
	// CONCURRENTLY in the other process would wait for it forever.
	for {
		var locked bool
		if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, migrationLock).Scan(&locked); err != nil {
			return fmt.Errorf("taking the migration lock: %w", err)
		}
		if locked {
			break
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for the migration lock: %w", ctx.Err())
		case <-time.After(500 * time.Millisecond):
		}
	}
	defer func() {
		// A fresh context: the lock must go even if ctx has been cancelled.
		if _, err := conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLock); err != nil {
			slog.Error("releasing the migration lock", "err", err)
		}
	}()

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		name TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	);
	ALTER TABLE schema_migrations ADD COLUMN IF NOT EXISTS checksum TEXT`); err != nil {
		return fmt.Errorf("creating schema_migrations: %w", err)
	}

	applied := map[string]*string{} // name -> checksum (nil: applied before checksums)
	var last string
	rows, err := conn.Query(ctx, `SELECT name, checksum FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("reading schema_migrations: %w", err)
	}
	for rows.Next() {
		var name string
		var sum *string
		if err := rows.Scan(&name, &sum); err != nil {
			rows.Close()
			return err
		}
		applied[name] = sum
		last = max(last, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading migrations dir: %w", err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".sql" {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	onDisk := map[string]bool{}
	for _, name := range files {
		onDisk[name] = true
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("reading migration %s: %w", name, err)
		}
		sum := fmt.Sprintf("%x", sha256.Sum256(content))

		if was, ok := applied[name]; ok {
			switch {
			case was == nil:
				// Applied before checksums were kept: trust the file as it is now.
				if _, err := conn.Exec(ctx, `UPDATE schema_migrations SET checksum = $2 WHERE name = $1`, name, sum); err != nil {
					return fmt.Errorf("recording checksum of %s: %w", name, err)
				}
			case *was != sum:
				return fmt.Errorf("migration %s was changed after it was applied; put the change in a new migration", name)
			}
			continue
		}
		if name < last {
			// Usually two branches took the same number; it still applies,
			// but its siblings may already depend on a different order.
			slog.Warn("applying a migration older than the latest applied one", "migration", name, "latest", last)
		}

		if strings.HasPrefix(string(content), noTransaction) {
			// CREATE INDEX CONCURRENTLY and the like can't run in a
			// transaction. Such a file should hold one statement, so a
			// failure leaves nothing half-done.
			if _, err := conn.Exec(ctx, string(content)); err != nil {
				return fmt.Errorf("applying migration %s: %w", name, err)
			}
			if _, err := conn.Exec(ctx, `INSERT INTO schema_migrations (name, checksum) VALUES ($1, $2)`, name, sum); err != nil {
				return fmt.Errorf("recording migration %s: %w", name, err)
			}
			slog.Info("migration applied", "migration", name)
			continue
		}

		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(content)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("applying migration %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name, checksum) VALUES ($1, $2)`, name, sum); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("recording migration %s: %w", name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("committing migration %s: %w", name, err)
		}
		slog.Info("migration applied", "migration", name)
	}
	for name := range applied {
		if !onDisk[name] {
			slog.Warn("applied migration has no file", "migration", name)
		}
	}
	return nil
}

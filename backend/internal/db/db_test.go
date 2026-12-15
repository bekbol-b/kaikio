package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// freshDB creates an empty database next to KAIKIO_TEST_DATABASE_URL for one
// test, so it doesn't race with the handler tests that reset that database.
func freshDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("KAIKIO_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("KAIKIO_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("kaikio_migrate_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := admin.Exec(ctx, `DROP DATABASE `+name); err != nil {
			t.Error(err)
		}
		admin.Close(ctx)
	})
	return pool
}

func writeMigration(t *testing.T, dir, name, sql string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(sql), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunMigrations(t *testing.T) {
	pool := freshDB(t)
	ctx := context.Background()
	dir := t.TempDir()
	writeMigration(t, dir, "0001_a.sql", `CREATE TABLE a (id INT)`)
	writeMigration(t, dir, "0002_idx.sql", "-- kaikio:no-transaction\nCREATE INDEX CONCURRENTLY a_idx ON a (id)")

	// Two processes at once: the lock lets only one apply each file.
	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- RunMigrations(ctx, pool, dir) }()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations WHERE checksum IS NOT NULL`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("recorded %d migrations, err %v", n, err)
	}

	// A migration applied before checksums gets one; nothing is re-applied.
	if _, err := pool.Exec(ctx, `UPDATE schema_migrations SET checksum = NULL WHERE name = '0001_a.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := RunMigrations(ctx, pool, dir); err != nil {
		t.Fatal(err)
	}

	// Editing an applied migration stops the start.
	writeMigration(t, dir, "0001_a.sql", `CREATE TABLE a (id BIGINT)`)
	err := RunMigrations(ctx, pool, dir)
	if err == nil || !strings.Contains(err.Error(), "0001_a.sql was changed") {
		t.Fatalf("edited migration: %v", err)
	}
}

// TestSchemaRules checks the real migrations against docs/database.md.
func TestSchemaRules(t *testing.T) {
	pool := freshDB(t)
	ctx := context.Background()
	if err := RunMigrations(ctx, pool, "../../migrations"); err != nil {
		t.Fatal(err)
	}

	// Every foreign key has an index that starts with its (first) column, so
	// deleting the parent doesn't read the whole child table.
	rows, err := pool.Query(ctx, `
		SELECT c.conrelid::regclass::text || '.' || c.conname FROM pg_constraint c
		 WHERE c.contype = 'f' AND NOT EXISTS (
			SELECT 1 FROM pg_index i WHERE i.indrelid = c.conrelid AND i.indkey[0] = c.conkey[1])`)
	if err != nil {
		t.Fatal(err)
	}
	missing, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Errorf("foreign keys without an index: %v", missing)
	}
}

// TestMigrationNumbers catches two branches that took the same number.
func TestMigrationNumbers(t *testing.T) {
	entries, err := os.ReadDir("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, e := range entries {
		num, _, ok := strings.Cut(e.Name(), "_")
		if !ok || len(num) != 4 {
			t.Errorf("%s: want NNNN_name.sql", e.Name())
			continue
		}
		if other, dup := seen[num]; dup {
			t.Errorf("%s and %s share number %s", other, e.Name(), num)
		}
		seen[num] = e.Name()
	}
}

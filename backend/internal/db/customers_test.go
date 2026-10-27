package db

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// wantViolation checks that err is the given Postgres error on the given
// constraint (or column, for NOT NULL).
func wantViolation(t *testing.T, what string, err error, code, name string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Errorf("%s: err = %v, want %s on %s", what, err, code, name)
		return
	}
	got := pgErr.ConstraintName
	if code == "23502" {
		got = pgErr.ColumnName
	}
	if pgErr.Code != code || got != name {
		t.Errorf("%s: got %s on %q, want %s on %s", what, pgErr.Code, got, code, name)
	}
}

// Migration 0018 adds customers and bookings.customer_id without touching
// the bookings already there.
func TestCustomersMigrationKeepsBookings(t *testing.T) {
	pool := freshDB(t)
	ctx := context.Background()
	dir := t.TempDir()
	migrateUpTo(t, ctx, dir, "0017_staff_clients.sql")
	if err := RunMigrations(ctx, pool, dir); err != nil {
		t.Fatal(err)
	}
	seedBusiness(t, pool)

	const snapshot = `SELECT string_agg(concat_ws('|', id, master_id, staff_id, client_id, client_name, client_phone,
		status, cancel_token, starts_at, updated_at), ',' ORDER BY id) FROM bookings`
	var before string
	if err := pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	migrateUpTo(t, ctx, dir, "0018_customers.sql")
	if err := RunMigrations(ctx, pool, dir); err != nil {
		t.Fatal(err)
	}
	var after string
	if err := pool.QueryRow(ctx, snapshot).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("bookings changed:\n before %s\n after  %s", before, after)
	}

	// An account whose owner books under the same phone as an old booking:
	// the old booking stays unlinked, matching by phone alone is not proof.
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash) VALUES (3, 'bermet@example.com', 'x');
		INSERT INTO customers (user_id) VALUES (3);`); err != nil {
		t.Fatal(err)
	}
	var linked, total int
	if err := pool.QueryRow(ctx, `SELECT count(customer_id), count(*) FROM bookings`).Scan(&linked, &total); err != nil {
		t.Fatal(err)
	}
	if linked != 0 || total != 3 {
		t.Errorf("linked %d of %d bookings, want 0 of 3", linked, total)
	}
}

func TestCustomersConstraints(t *testing.T) {
	pool := freshDB(t)
	ctx := context.Background()
	if err := RunMigrations(ctx, pool, "../../migrations"); err != nil {
		t.Fatal(err)
	}
	seedBusiness(t, pool)
	exec := func(sql string, args ...any) error {
		_, err := pool.Exec(ctx, sql, args...)
		return err
	}

	// User 1 owns the business aiza-nails and is a customer too.
	var customer int64
	if err := pool.QueryRow(ctx, `INSERT INTO customers (user_id) VALUES (1) RETURNING id`).Scan(&customer); err != nil {
		t.Fatal(err)
	}
	wantViolation(t, "second customer for one account",
		exec(`INSERT INTO customers (user_id) VALUES (1)`), "23505", "customers_user_id_key")
	wantViolation(t, "customer without an account",
		exec(`INSERT INTO customers (user_id) VALUES (NULL)`), "23502", "user_id")
	wantViolation(t, "customer of a missing account",
		exec(`INSERT INTO customers (user_id) VALUES (999)`), "23503", "customers_user_id_fkey")

	// A booking keeps its card at the business and may name the customer.
	if err := exec(`UPDATE bookings SET customer_id = $1 WHERE cancel_token = 't1'`, customer); err != nil {
		t.Fatal(err)
	}
	wantViolation(t, "booking of a missing customer",
		exec(`UPDATE bookings SET customer_id = 999 WHERE cancel_token = 't2'`), "23503", "bookings_customer_id_fkey")
	wantViolation(t, "booking without a client card",
		exec(`UPDATE bookings SET client_id = NULL WHERE cancel_token = 't1'`), "23502", "client_id")

	// Bookings are history: neither the customer nor the account goes while
	// a booking names them.
	wantViolation(t, "delete a customer with bookings",
		exec(`DELETE FROM customers WHERE id = $1`, customer), "23503", "bookings_customer_id_fkey")
	if err := exec(`UPDATE bookings SET customer_id = NULL`); err != nil {
		t.Fatal(err)
	}
	wantViolation(t, "delete an account with a customer",
		exec(`DELETE FROM users WHERE id = 1`), "23503", "customers_user_id_fkey")

	var touched bool
	if err := pool.QueryRow(ctx, `UPDATE customers SET created_at = created_at - interval '1 day'
		WHERE id = $1 RETURNING updated_at > created_at`, customer).Scan(&touched); err != nil || !touched {
		t.Errorf("updated_at not set by the trigger: %v %v", touched, err)
	}
}

// seedBusiness adds two masters with their staff, client cards and three
// bookings, as the code writes them after migration 0017.
func seedBusiness(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO users (id, email, password_hash) VALUES (1, 'aiza@example.com', 'x'), (2, 'nuria@example.com', 'x');
		INSERT INTO masters (id, user_id, slug, display_name) VALUES (10, 1, 'aiza-nails', 'Aiza'), (20, 2, 'nuria-brows', 'Nuria');
		INSERT INTO staff (master_id, user_id, display_name) VALUES (10, 1, 'Aiza'), (20, 2, 'Nuria');
		INSERT INTO clients (master_id, phone, name) VALUES (10, '+996555123456', 'Бермет'), (20, '+996555123456', 'Бермет');
		INSERT INTO bookings (master_id, staff_id, client_id, service_name, price, duration_min, client_name, client_phone,
		                      starts_at, ends_at, status, cancel_token)
		SELECT s.master_id, s.id, c.id, 'Manicure', 800, 60, 'Бермет', '+996555123456', v.starts_at, v.starts_at + interval '1 hour', v.status, v.token
		  FROM (VALUES (10, '2026-10-01 10:00+06'::timestamptz, 'completed', 't1'),
		               (10, '2026-11-01 10:00+06'::timestamptz, 'confirmed', 't2'),
		               (20, '2026-10-02 10:00+06'::timestamptz, 'cancelled_client', 't3')) v(master_id, starts_at, status, token)
		  JOIN staff s ON s.master_id = v.master_id JOIN clients c ON c.master_id = v.master_id;`)
	if err != nil {
		t.Fatal(err)
	}
}

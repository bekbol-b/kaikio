package db

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// migrateUpTo applies the repo's migrations up to and including last.
func migrateUpTo(t *testing.T, ctx context.Context, dir string, last string) {
	t.Helper()
	files, err := filepath.Glob("../../migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if filepath.Base(f) > last {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		writeMigration(t, dir, filepath.Base(f), string(data))
	}
}

// Migration 0017 fills staff, owners and clients from the data before it.
func TestStaffClientsBackfill(t *testing.T) {
	pool := freshDB(t)
	ctx := context.Background()
	dir := t.TempDir()
	migrateUpTo(t, ctx, dir, "0016_booking_events_kind.sql")
	if err := RunMigrations(ctx, pool, dir); err != nil {
		t.Fatal(err)
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash) VALUES (1, 'aiza@example.com', 'x'), (2, 'nuria@example.com', 'x');
		INSERT INTO masters (id, user_id, slug, display_name) VALUES (10, 1, 'aiza-nails', 'Aiza'), (20, 2, 'nuria-brows', 'Nuria');
		INSERT INTO bookings (master_id, service_name, price, duration_min, client_name, client_phone,
		                      starts_at, ends_at, cancel_token, created_at) VALUES
			(10, 'Manicure', 800, 60, 'Бермет', '+996555123456', '2026-10-01 10:00+06', '2026-10-01 11:00+06', 't1', '2026-09-01'),
			(10, 'Manicure', 800, 60, 'Бермет Касымова', '+996555123456', '2026-10-08 10:00+06', '2026-10-08 11:00+06', 't2', '2026-09-20'),
			(10, 'Manicure', 800, 60, 'Асель', '+996700000001', '2026-10-09 10:00+06', '2026-10-09 11:00+06', 't3', '2026-09-21'),
			(20, 'Brows', 600, 45, 'Бермет', '+996555123456', '2026-10-01 10:00+06', '2026-10-01 10:45+06', 't4', '2026-09-02');
		INSERT INTO client_notes (master_id, client_phone, note) VALUES (10, '+996555123456', 'Любит нюд'), (20, '+996999999999', 'Без записей');`)
	if err != nil {
		t.Fatal(err)
	}
	migrateUpTo(t, ctx, dir, "0017_staff_clients.sql")
	if err := RunMigrations(ctx, pool, dir); err != nil {
		t.Fatal(err)
	}

	var owners, staff int
	if err := pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM business_members m JOIN masters ms ON ms.id = m.master_id AND ms.user_id = m.user_id WHERE role = 'owner'),
		(SELECT count(*) FROM staff s JOIN masters ms ON ms.id = s.master_id AND ms.user_id = s.user_id AND ms.display_name = s.display_name)`,
	).Scan(&owners, &staff); err != nil {
		t.Fatal(err)
	}
	if owners != 2 || staff != 2 {
		t.Errorf("owners = %d, staff = %d, want one each per master", owners, staff)
	}

	type client struct{ name, note string }
	got := map[[2]string]client{}
	rows, err := pool.Query(ctx, `SELECT master_id::text, phone, name, note FROM clients`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var master, phone string
		var c client
		if err := rows.Scan(&master, &phone, &c.name, &c.note); err != nil {
			t.Fatal(err)
		}
		got[[2]string{master, phone}] = c
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := map[[2]string]client{
		{"10", "+996555123456"}: {"Бермет Касымова", "Любит нюд"}, // the latest name
		{"10", "+996700000001"}: {"Асель", ""},
		{"20", "+996555123456"}: {"Бермет", ""}, // another master's client is another row
		{"20", "+996999999999"}: {"", "Без записей"},
	}
	if len(got) != len(want) {
		t.Errorf("clients = %v", got)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("client %v = %+v, want %+v", k, got[k], w)
		}
	}

	var wrong int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM bookings b
		JOIN staff s ON s.id = b.staff_id JOIN clients c ON c.id = b.client_id
		WHERE s.master_id <> b.master_id OR c.master_id <> b.master_id OR c.phone <> b.client_phone`).Scan(&wrong); err != nil {
		t.Fatal(err)
	}
	if wrong != 0 {
		t.Errorf("%d bookings point at the wrong staff or client", wrong)
	}
}

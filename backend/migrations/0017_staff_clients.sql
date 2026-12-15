-- ADR 0013, step one (expand): owners, staff and clients next to the
-- current tables, filled from them. masters stays what a business will be
-- (the page, its settings and its owner) and is renamed in a later step;
-- until salons arrive every master has exactly one staff row. The code
-- writes the new tables and columns alongside the old ones; reads move over
-- in the next steps, and the old columns go after that.

-- Who manages a business. The account that made it is its owner.
CREATE TABLE business_members (
    master_id  BIGINT NOT NULL REFERENCES masters (id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role       TEXT NOT NULL CHECK (role IN ('owner', 'admin', 'staff')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (master_id, user_id)
);
CREATE INDEX business_members_user_id_idx ON business_members (user_id);
INSERT INTO business_members (master_id, user_id, role, created_at)
SELECT id, user_id, 'owner', created_at FROM masters;

-- Who does the work. Someone on staff may have no account of their own.
-- CASCADE like every table of a master for now; soft delete of businesses
-- (ADR 0012) replaces it.
CREATE TABLE staff (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    master_id    BIGINT NOT NULL REFERENCES masters (id) ON DELETE CASCADE,
    user_id      BIGINT REFERENCES users (id) ON DELETE SET NULL,
    display_name TEXT NOT NULL,
    is_active    BOOLEAN NOT NULL DEFAULT true,
    sort_order   INT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT staff_id_master_id_key UNIQUE (id, master_id)
);
CREATE INDEX staff_master_id_idx ON staff (master_id, sort_order);
CREATE INDEX staff_user_id_idx ON staff (user_id) WHERE user_id IS NOT NULL;
CREATE TRIGGER staff_set_updated_at BEFORE UPDATE ON staff
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
INSERT INTO staff (master_id, user_id, display_name, created_at)
SELECT id, user_id, display_name, created_at FROM masters;

-- A client of a business, one per phone. The name is the one from their
-- latest booking; the note is the master's (from client_notes).
CREATE TABLE clients (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    master_id  BIGINT NOT NULL REFERENCES masters (id) ON DELETE CASCADE,
    phone      TEXT NOT NULL,
    name       TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT clients_master_id_phone_key UNIQUE (master_id, phone),
    CONSTRAINT clients_id_master_id_key UNIQUE (id, master_id)
);
CREATE TRIGGER clients_set_updated_at BEFORE UPDATE ON clients
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
INSERT INTO clients (master_id, phone, name, created_at)
SELECT DISTINCT ON (master_id, client_phone) master_id, client_phone, client_name,
       min(created_at) OVER (PARTITION BY master_id, client_phone)
  FROM bookings
 ORDER BY master_id, client_phone, created_at DESC;
INSERT INTO clients (master_id, phone, note)
SELECT master_id, client_phone, note FROM client_notes
    ON CONFLICT (master_id, phone) DO UPDATE SET note = EXCLUDED.note;

-- Each booking names who does it and for whom. The composite keys keep both
-- inside the booking's business. NO ACTION, not RESTRICT, so deleting a
-- master still cascades through bookings and staff in one statement.
ALTER TABLE bookings ADD COLUMN staff_id BIGINT, ADD COLUMN client_id BIGINT;
UPDATE bookings b SET staff_id = s.id FROM staff s WHERE s.master_id = b.master_id;
UPDATE bookings b SET client_id = c.id FROM clients c
 WHERE c.master_id = b.master_id AND c.phone = b.client_phone;
ALTER TABLE bookings
    ALTER COLUMN staff_id SET NOT NULL,
    ALTER COLUMN client_id SET NOT NULL,
    ADD CONSTRAINT bookings_staff_id_master_id_fkey FOREIGN KEY (staff_id, master_id) REFERENCES staff (id, master_id),
    ADD CONSTRAINT bookings_client_id_master_id_fkey FOREIGN KEY (client_id, master_id) REFERENCES clients (id, master_id),
    -- The same rule as bookings_no_overlap, per person. With one staff per
    -- master they agree; the per-master one goes when a salon has several.
    ADD CONSTRAINT bookings_staff_no_overlap EXCLUDE USING gist (
        staff_id WITH =,
        tstzrange(starts_at, ends_at) WITH &&
    ) WHERE (status = 'confirmed');
CREATE INDEX bookings_client_id_idx ON bookings (client_id, starts_at DESC);

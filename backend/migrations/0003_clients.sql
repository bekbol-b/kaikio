-- Stage 2a: bookings the master adds by hand, the master's client base,
-- and an Instagram link on the public page.

ALTER TABLE masters ADD COLUMN instagram TEXT NOT NULL DEFAULT '';

ALTER TABLE bookings ADD COLUMN source TEXT NOT NULL DEFAULT 'online'
    CHECK (source IN ('online', 'manual'));

-- Clients are not a table of their own: a master's client is every
-- distinct phone in their bookings. Only the master's private note is stored.
CREATE INDEX bookings_master_phone_idx ON bookings (master_id, client_phone);

CREATE TABLE client_notes (
    master_id BIGINT NOT NULL REFERENCES masters(id) ON DELETE CASCADE,
    client_phone TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (master_id, client_phone)
);

-- Bring stored Kyrgyz numbers to the +996XXXXXXXXX form the API now saves,
-- so earlier bookings of one client group together.
UPDATE bookings SET client_phone = '+996' || substr(client_phone, 2) WHERE client_phone ~ '^0[0-9]{9}$';
UPDATE bookings SET client_phone = '+' || client_phone WHERE client_phone ~ '^996[0-9]{9}$';
UPDATE bookings SET client_phone = '+996' || client_phone WHERE client_phone ~ '^[1-9][0-9]{8}$';
UPDATE masters SET phone = '+996' || substr(phone, 2) WHERE phone ~ '^0[0-9]{9}$';
UPDATE masters SET phone = '+' || phone WHERE phone ~ '^996[0-9]{9}$';
UPDATE masters SET phone = '+996' || phone WHERE phone ~ '^[1-9][0-9]{8}$';

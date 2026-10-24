CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE users ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT 'ru'
    CHECK (locale IN ('ky', 'ru', 'en'));

-- One master profile per account (v1: solo masters).
CREATE TABLE masters (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    slug TEXT NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$'),
    display_name TEXT NOT NULL,
    bio TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    timezone TEXT NOT NULL DEFAULT 'Asia/Bishkek',
    locale TEXT NOT NULL DEFAULT 'ru' CHECK (locale IN ('ky', 'ru', 'en')),
    slot_step_min INT NOT NULL DEFAULT 15 CHECK (slot_step_min IN (5, 10, 15, 20, 30, 60)),
    booking_horizon_days INT NOT NULL DEFAULT 30 CHECK (booking_horizon_days BETWEEN 1 AND 365),
    min_notice_min INT NOT NULL DEFAULT 60 CHECK (min_notice_min BETWEEN 0 AND 10080),
    is_published BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE services (
    id BIGSERIAL PRIMARY KEY,
    master_id BIGINT NOT NULL REFERENCES masters(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price INT NOT NULL CHECK (price >= 0), -- whole som
    duration_min INT NOT NULL CHECK (duration_min BETWEEN 5 AND 720),
    is_active BOOLEAN NOT NULL DEFAULT true,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX services_master_idx ON services (master_id, sort_order, id);

-- Weekly working intervals in the master's timezone. Several intervals on
-- one weekday leave breaks between them; a weekday with none is a day off.
CREATE TABLE working_hours (
    id BIGSERIAL PRIMARY KEY,
    master_id BIGINT NOT NULL REFERENCES masters(id) ON DELETE CASCADE,
    weekday SMALLINT NOT NULL CHECK (weekday BETWEEN 1 AND 7), -- ISO: 1 = Monday
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    CHECK (start_time < end_time)
);
CREATE INDEX working_hours_master_idx ON working_hours (master_id, weekday, start_time);

-- One-off days off, vacations, or blocked hours.
CREATE TABLE time_off (
    id BIGSERIAL PRIMARY KEY,
    master_id BIGINT NOT NULL REFERENCES masters(id) ON DELETE CASCADE,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (starts_at < ends_at)
);
CREATE INDEX time_off_master_idx ON time_off (master_id, ends_at);

CREATE TABLE bookings (
    id BIGSERIAL PRIMARY KEY,
    master_id BIGINT NOT NULL REFERENCES masters(id) ON DELETE CASCADE,
    service_id BIGINT REFERENCES services(id) ON DELETE SET NULL,
    -- Snapshot of the service at booking time.
    service_name TEXT NOT NULL,
    price INT NOT NULL,
    duration_min INT NOT NULL,
    client_name TEXT NOT NULL,
    client_phone TEXT NOT NULL,
    client_note TEXT NOT NULL DEFAULT '',
    client_locale TEXT NOT NULL DEFAULT 'ru' CHECK (client_locale IN ('ky', 'ru', 'en')),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'confirmed'
        CHECK (status IN ('confirmed', 'cancelled_client', 'cancelled_master', 'completed', 'no_show')),
    cancel_token TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (starts_at < ends_at),
    -- Two active bookings of one master can never overlap.
    CONSTRAINT bookings_no_overlap EXCLUDE USING gist (
        master_id WITH =,
        tstzrange(starts_at, ends_at) WITH &&
    ) WHERE (status = 'confirmed')
);
CREATE INDEX bookings_master_time_idx ON bookings (master_id, starts_at);

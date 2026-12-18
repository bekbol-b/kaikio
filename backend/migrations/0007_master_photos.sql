-- Photos of the master's work (#7), shown on the booking page.
CREATE TABLE master_photos (
    id BIGSERIAL PRIMARY KEY,
    master_id BIGINT NOT NULL REFERENCES masters(id) ON DELETE CASCADE,
    -- Where the file is in storage (storage.Store), e.g. photos/7/3f9a….jpg
    storage_key TEXT NOT NULL UNIQUE,
    width INT NOT NULL,
    height INT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX master_photos_master_idx ON master_photos (master_id, sort_order);

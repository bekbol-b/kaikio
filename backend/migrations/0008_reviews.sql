-- Client reviews after a visit (#8): one per booking, left from the client's
-- booking page. The master may answer, and hide the text for one of a few
-- reasons; a hidden review still shows its stars and the reason on the page
-- and counts in the average, so the rating stays honest.
CREATE TABLE reviews (
    id BIGSERIAL PRIMARY KEY,
    booking_id BIGINT NOT NULL UNIQUE REFERENCES bookings(id) ON DELETE CASCADE,
    master_id BIGINT NOT NULL REFERENCES masters(id) ON DELETE CASCADE,
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text TEXT NOT NULL DEFAULT '',
    reply TEXT NOT NULL DEFAULT '',
    replied_at TIMESTAMPTZ,
    -- NULL: shown. Otherwise why the master hid the text.
    hidden_reason TEXT CHECK (hidden_reason IN ('rude', 'personal', 'off_topic')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX reviews_master_idx ON reviews (master_id, id DESC);

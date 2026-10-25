-- History of a booking (ADR 0013): who changed what and when. Rows are only
-- added. Status changes are recorded first; moves and creation follow as
-- their code moves to internal/booking.
CREATE TABLE booking_events (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- CASCADE for now: a booking is only deleted with its master's account.
    -- Soft delete of accounts (ADR 0012) will turn this into RESTRICT.
    booking_id  BIGINT NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    actor       TEXT NOT NULL CHECK (actor IN ('master', 'client')),
    from_status TEXT NOT NULL,
    to_status   TEXT NOT NULL,
    message     TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX booking_events_booking_id_idx ON booking_events (booking_id, id);

-- booking_events records creation and moves too, not only status changes.
-- kind says which; a move keeps the old and the new start. Existing rows are
-- all status changes.
ALTER TABLE booking_events
    ADD COLUMN kind TEXT NOT NULL DEFAULT 'status'
        CHECK (kind IN ('created', 'status', 'moved', 'accepted')),
    ADD COLUMN from_starts_at TIMESTAMPTZ,
    ADD COLUMN to_starts_at   TIMESTAMPTZ;
-- From now on the code names the kind of every event.
ALTER TABLE booking_events ALTER COLUMN kind DROP DEFAULT;

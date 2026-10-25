-- Bring the schema in line with docs/database.md (ADR 0012) where it is cheap.

-- Deleting a service sets bookings.service_id to NULL; without an index that
-- reads every booking.
CREATE INDEX bookings_service_idx ON bookings (service_id);

-- A review belongs to the master of its booking. The pair is now one foreign
-- key, so a review can't point at one master's booking and another master.
UPDATE reviews r SET master_id = b.master_id
  FROM bookings b WHERE b.id = r.booking_id AND r.master_id <> b.master_id;
ALTER TABLE bookings ADD CONSTRAINT bookings_id_master_id_key UNIQUE (id, master_id);
ALTER TABLE reviews
    ADD CONSTRAINT reviews_booking_id_master_id_fkey FOREIGN KEY (booking_id, master_id)
        REFERENCES bookings (id, master_id) ON DELETE CASCADE,
    DROP CONSTRAINT reviews_booking_id_fkey;

-- updated_at is set by the database on every UPDATE, not by each query.
-- Not on bookings yet: the Telegram reminders read bookings.updated_at as
-- "when the time was booked or moved", and the outbox (ADR 0013) replaces that.
CREATE FUNCTION set_updated_at() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END
$$;
CREATE TRIGGER masters_set_updated_at BEFORE UPDATE ON masters
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER services_set_updated_at BEFORE UPDATE ON services
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER client_notes_set_updated_at BEFORE UPDATE ON client_notes
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

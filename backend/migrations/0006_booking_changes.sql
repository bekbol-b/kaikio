-- "Can't make it" (#15): the master moves or cancels a booking with a note
-- to the client, and the client sees it on their booking page.

-- What the master wrote to the client when moving or cancelling.
ALTER TABLE bookings ADD COLUMN master_message TEXT NOT NULL DEFAULT '';
-- The start time before the master moved the booking. Set until the client
-- accepts the new time or picks another one.
ALTER TABLE bookings ADD COLUMN moved_from TIMESTAMPTZ;

-- Chat between the master and the client about one booking (#11). The client
-- reaches it with the booking's token, the master from the cabinet. read_at is
-- when the other side opened the chat after the message came.
CREATE TABLE booking_messages (
    id         BIGSERIAL PRIMARY KEY,
    booking_id BIGINT NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    author     TEXT NOT NULL CHECK (author IN ('client', 'master')),
    body       TEXT NOT NULL CHECK (length(body) BETWEEN 1 AND 1000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at    TIMESTAMPTZ
);
CREATE INDEX booking_messages_booking_idx ON booking_messages (booking_id, id);
-- The cabinet's "new messages" looks for unread client messages.
CREATE INDEX booking_messages_unread_idx ON booking_messages (booking_id) WHERE author = 'client' AND read_at IS NULL;

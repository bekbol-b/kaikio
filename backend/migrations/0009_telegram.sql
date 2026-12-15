-- Telegram notifications (#5). A client connects the bot from their booking
-- page, so the chat belongs to that booking (phones aren't verified, so a
-- chat is never matched by phone). A master connects from the cabinet with a
-- one-time code. reminded_* make each reminder go out once; moving a booking
-- clears them.
ALTER TABLE bookings
    ADD COLUMN telegram_chat_id BIGINT,
    ADD COLUMN reminded_24h_at TIMESTAMPTZ,
    ADD COLUMN reminded_2h_at TIMESTAMPTZ;
CREATE INDEX bookings_reminders_idx ON bookings (starts_at)
    WHERE status = 'confirmed' AND telegram_chat_id IS NOT NULL;

ALTER TABLE masters
    ADD COLUMN telegram_chat_id BIGINT,
    ADD COLUMN telegram_link_code TEXT UNIQUE;

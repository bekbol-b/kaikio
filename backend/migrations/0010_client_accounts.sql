-- Client accounts (#9). A client signs in through the Telegram bot by
-- sharing their contact: Telegram has verified that number, so the phone in
-- a session is trusted and shows every booking made with it.
--
-- client_logins: one sign-in attempt from a browser. The browser keeps the
-- secret (only its hash is stored) and asks with it until the bot confirms.
CREATE TABLE client_logins (
    code         TEXT PRIMARY KEY,
    secret_hash  TEXT NOT NULL,
    chat_id      BIGINT,
    phone        TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    confirmed_at TIMESTAMPTZ
);
CREATE INDEX client_logins_chat_idx ON client_logins (chat_id) WHERE confirmed_at IS NULL;

CREATE TABLE client_sessions (
    token_hash TEXT PRIMARY KEY,
    phone      TEXT NOT NULL,
    chat_id    BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

-- "My bookings" looks bookings up by phone across masters.
CREATE INDEX bookings_client_phone_idx ON bookings (client_phone, starts_at DESC);

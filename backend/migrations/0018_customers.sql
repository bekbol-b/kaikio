-- ADR 0014: a customer is the client side of an account. users stays the one
-- account of a person; the same account can book with any business through
-- its customers row and run a business of its own through business_members.
-- clients stays each business's own card for a person (name, note), and a
-- booking keeps pointing at it.
--
-- Expand only: nothing writes these yet. Existing bookings keep
-- customer_id NULL. They are not matched by phone, because the phone in a
-- booking was typed in and nobody checked it.

CREATE TABLE customers (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- RESTRICT: accounts are deleted softly (ADR 0012), a customer with
    -- bookings must not vanish with one.
    user_id    BIGINT NOT NULL CONSTRAINT customers_user_id_fkey REFERENCES users (id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- One customer per account, one for the whole platform. Also the index
    -- of the foreign key.
    CONSTRAINT customers_user_id_key UNIQUE (user_id)
);
CREATE TRIGGER customers_set_updated_at BEFORE UPDATE ON customers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- The signed-in customer who booked. NULL when nobody was signed in: every
-- booking made so far, and one a master adds by hand. client_id stays
-- NOT NULL, so every booking still has its card at the business.
ALTER TABLE bookings ADD COLUMN customer_id BIGINT
    CONSTRAINT bookings_customer_id_fkey REFERENCES customers (id) ON DELETE RESTRICT;
-- The customer's own bookings across businesses, newest first.
CREATE INDEX bookings_customer_id_idx ON bookings (customer_id, starts_at DESC)
    WHERE customer_id IS NOT NULL;

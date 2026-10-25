-- name: LockBookingForMaster :one
-- The booking row, locked until the transaction ends so two changes can't
-- interleave.
SELECT id, master_id, status, starts_at, duration_min, moved_from FROM bookings
 WHERE id = @id AND master_id = @master_id
   FOR UPDATE;

-- name: LockBookingByToken :one
SELECT id, master_id, status, starts_at, duration_min, moved_from FROM bookings
 WHERE cancel_token = @token
   FOR UPDATE;

-- name: InsertBooking :one
-- The name, price and length are copied, so the booking keeps them
-- when the master edits the service later. The client row is made or gets
-- the latest name; the work goes to the master as their one staff row
-- (ADR 0013, until a salon can pick someone).
WITH client AS (
    INSERT INTO clients (master_id, phone, name) VALUES (@master_id, @client_phone, @client_name)
    ON CONFLICT (master_id, phone) DO UPDATE SET name = EXCLUDED.name
    RETURNING id
)
INSERT INTO bookings (master_id, staff_id, client_id, service_id, service_name, price, duration_min,
                      client_name, client_phone, client_note, client_locale, starts_at, ends_at,
                      cancel_token, source, telegram_chat_id)
SELECT @master_id, (SELECT s.id FROM staff s WHERE s.master_id = @master_id ORDER BY s.id LIMIT 1),
       client.id, @service_id, @service_name, @price, @duration_min,
       @client_name, @client_phone, @client_note, @client_locale, @starts_at, @ends_at,
       @cancel_token, @source, @telegram_chat_id
  FROM client
RETURNING id;

-- name: SetBookingStatus :exec
-- master_message is what the master wrote to the client; it changes only
-- when the master cancels.
UPDATE bookings
   SET status = @status,
       master_message = CASE WHEN @status = 'cancelled_master' THEN @master_message ELSE master_message END,
       updated_at = now()
 WHERE id = @id;

-- name: MoveBookingByMaster :exec
-- moved_from keeps the time the client chose across repeated moves, and is
-- cleared when the booking goes back to that time. Reminders are sent again
-- for the new time.
UPDATE bookings
   SET moved_from = NULLIF(COALESCE(moved_from, starts_at), @starts_at::timestamptz),
       starts_at = @starts_at,
       ends_at = @ends_at,
       master_message = @master_message,
       updated_at = now(), reminded_24h_at = NULL, reminded_2h_at = NULL
 WHERE id = @id;

-- name: RescheduleBookingByClient :exec
-- A new time picked by the client answers any move or cancellation by the master.
UPDATE bookings
   SET starts_at = @starts_at,
       ends_at = @ends_at,
       status = 'confirmed', moved_from = NULL, master_message = '',
       updated_at = now(), reminded_24h_at = NULL, reminded_2h_at = NULL
 WHERE id = @id;

-- name: AcceptBookingMove :exec
UPDATE bookings SET moved_from = NULL WHERE id = @id;

-- name: AddBookingEvent :exec
INSERT INTO booking_events (booking_id, kind, actor, from_status, to_status, from_starts_at, to_starts_at, message)
VALUES (@booking_id, @kind, @actor, @from_status, @to_status, @from_starts_at, @to_starts_at, @message);

-- name: GetBooking :one
-- Everything the cabinet and the client's page show about a booking.
SELECT b.id, b.service_id, b.service_name, b.price, b.duration_min, b.client_name, b.client_phone,
       b.client_note, b.client_locale, b.starts_at, b.ends_at, b.status, b.source, b.created_at,
       b.master_message, b.moved_from, b.cancel_token, r.rating AS review_rating
  FROM bookings b
  LEFT JOIN reviews r ON r.booking_id = b.id
 WHERE b.id = @id;

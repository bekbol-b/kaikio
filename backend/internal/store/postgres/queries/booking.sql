-- name: LockBookingForMaster :one
-- The booking row, locked until the transaction ends so two status changes
-- can't interleave.
SELECT id, status, starts_at FROM bookings
 WHERE id = @id AND master_id = @master_id
   FOR UPDATE;

-- name: LockBookingByToken :one
SELECT id, status, starts_at FROM bookings
 WHERE cancel_token = @token
   FOR UPDATE;

-- name: SetBookingStatus :exec
-- master_message is what the master wrote to the client; it changes only
-- when the master cancels.
UPDATE bookings
   SET status = @status,
       master_message = CASE WHEN @status = 'cancelled_master' THEN @master_message ELSE master_message END,
       updated_at = now()
 WHERE id = @id;

-- name: AddBookingEvent :exec
INSERT INTO booking_events (booking_id, actor, from_status, to_status, message)
VALUES (@booking_id, @actor, @from_status, @to_status, @message);

-- name: GetBooking :one
-- Everything the cabinet and the client's page show about a booking.
SELECT b.id, b.service_id, b.service_name, b.price, b.duration_min, b.client_name, b.client_phone,
       b.client_note, b.client_locale, b.starts_at, b.ends_at, b.status, b.source, b.created_at,
       b.master_message, b.moved_from, b.cancel_token, r.rating AS review_rating
  FROM bookings b
  LEFT JOIN reviews r ON r.booking_id = b.id
 WHERE b.id = @id;

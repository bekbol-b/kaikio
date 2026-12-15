-- name: ListClients :many
-- A visit is a booking marked completed, or a confirmed one already over.
SELECT c.phone, c.name, c.note,
       count(*)::int AS bookings,
       (count(*) FILTER (WHERE b.status = 'completed' OR (b.status = 'confirmed' AND b.ends_at < now())))::int AS visits,
       (count(*) FILTER (WHERE b.status = 'no_show'))::int AS no_shows,
       COALESCE(sum(b.price) FILTER (WHERE b.status = 'completed' OR (b.status = 'confirmed' AND b.ends_at < now())), 0)::int AS spent,
       min(b.starts_at)::timestamptz AS first_at,
       max(b.starts_at) FILTER (WHERE b.status = 'completed' OR (b.status = 'confirmed' AND b.ends_at < now())) AS last_visit,
       min(b.starts_at) FILTER (WHERE b.status = 'confirmed' AND b.starts_at >= now()) AS next_at
  FROM clients c
  JOIN bookings b ON b.client_id = c.id
 WHERE c.master_id = @master_id AND (@phone::text = '' OR c.phone = @phone::text)
 GROUP BY c.id
 ORDER BY max(b.starts_at) DESC;

-- name: ClientBookings :many
SELECT b.id, b.service_id, b.service_name, b.price, b.duration_min, b.client_name, b.client_phone,
       b.client_note, b.client_locale, b.starts_at, b.ends_at, b.status, b.source, b.created_at,
       b.master_message, b.moved_from, b.cancel_token, r.rating AS review_rating
  FROM bookings b
  JOIN clients c ON c.id = b.client_id
  LEFT JOIN reviews r ON r.booking_id = b.id
 WHERE c.master_id = @master_id AND c.phone = @phone
 ORDER BY b.starts_at DESC;

-- name: SetClientNote :execrows
-- client_notes keeps a copy for one release, so the code before this one
-- still shows the note after a rollback (ADR 0013, step two).
WITH old AS (
    INSERT INTO client_notes (master_id, client_phone, note)
    SELECT c.master_id, c.phone, @note FROM clients c WHERE c.master_id = @master_id AND c.phone = @phone
    ON CONFLICT (master_id, client_phone) DO UPDATE SET note = EXCLUDED.note
)
UPDATE clients cl SET note = @note WHERE cl.master_id = @master_id AND cl.phone = @phone;

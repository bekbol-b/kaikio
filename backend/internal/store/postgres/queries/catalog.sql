-- name: ListServices :many
SELECT id, master_id, name, description, details, translations, price, duration_min, is_active, sort_order
  FROM services
 WHERE master_id = @master_id AND (is_active OR NOT @only_active::boolean)
 ORDER BY sort_order, id;

-- name: GetService :one
SELECT id, master_id, name, description, details, translations, price, duration_min, is_active, sort_order
  FROM services
 WHERE id = @id AND master_id = @master_id AND (is_active OR NOT @only_active::boolean);

-- name: CreateService :one
INSERT INTO services (master_id, name, description, details, translations, price, duration_min, is_active, sort_order)
VALUES (@master_id, @name, @description, @details, @translations, @price, @duration_min, @is_active, @sort_order)
RETURNING id, master_id, name, description, details, translations, price, duration_min, is_active, sort_order;

-- name: UpdateService :one
-- A NULL details or translations keeps what is stored.
UPDATE services
   SET name = @name, description = @description,
       details = COALESCE(sqlc.narg(details)::jsonb, details),
       translations = COALESCE(sqlc.narg(translations)::jsonb, translations),
       price = @price, duration_min = @duration_min, is_active = @is_active, sort_order = @sort_order
 WHERE id = @id AND master_id = @master_id
RETURNING id, master_id, name, description, details, translations, price, duration_min, is_active, sort_order;

-- name: DeleteService :execrows
DELETE FROM services WHERE id = @id AND master_id = @master_id;

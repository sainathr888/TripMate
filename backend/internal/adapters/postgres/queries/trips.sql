-- name: ListTrips :many
SELECT id, name, status, version FROM trips ORDER BY created_at, id;

-- name: GetTrip :one
SELECT id, name, status, version FROM trips WHERE id = $1;

-- name: InsertTrip :exec
INSERT INTO trips (id, name, status, version) VALUES ($1, $2, $3, $4);

-- name: UpdateTripIfVersion :execrows
UPDATE trips
SET status = sqlc.arg(status), version = sqlc.arg(version), updated_at = now()
WHERE id = sqlc.arg(id) AND version = sqlc.arg(expected_version);

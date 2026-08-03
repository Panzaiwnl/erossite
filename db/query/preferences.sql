-- name: GetPreferences :one
SELECT * FROM preferences WHERE user_id = $1;

-- name: UpsertPreferences :one
INSERT INTO preferences (user_id, interested_in, minimum_age, maximum_age, maximum_distance_km)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id) DO UPDATE SET
    interested_in = EXCLUDED.interested_in,
    minimum_age = EXCLUDED.minimum_age,
    maximum_age = EXCLUDED.maximum_age,
    maximum_distance_km = EXCLUDED.maximum_distance_km,
    updated_at = now()
RETURNING *;

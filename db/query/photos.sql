-- name: ListProfilePhotos :many
SELECT * FROM profile_photos WHERE user_id = $1 ORDER BY position;

-- name: CreateProfilePhoto :one
INSERT INTO profile_photos (user_id, storage_path, position)
VALUES ($1, $2, $3)
RETURNING *;

-- name: DeleteProfilePhoto :execrows
DELETE FROM profile_photos WHERE id = $1 AND user_id = $2;

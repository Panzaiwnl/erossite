-- name: GetProfile :one
SELECT * FROM profiles WHERE user_id = $1 AND status <> 'deleted';

-- name: UpsertProfile :one
INSERT INTO profiles (
    user_id, display_name, birth_date, gender, looking_for, bio,
    zodiac_sign, occupation, education, free_time, city, latitude,
    longitude, profile_completion
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14
)
ON CONFLICT (user_id) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    birth_date = EXCLUDED.birth_date,
    gender = EXCLUDED.gender,
    looking_for = EXCLUDED.looking_for,
    bio = EXCLUDED.bio,
    zodiac_sign = EXCLUDED.zodiac_sign,
    occupation = EXCLUDED.occupation,
    education = EXCLUDED.education,
    free_time = EXCLUDED.free_time,
    city = EXCLUDED.city,
    latitude = EXCLUDED.latitude,
    longitude = EXCLUDED.longitude,
    profile_completion = EXCLUDED.profile_completion,
    updated_at = now()
RETURNING *;

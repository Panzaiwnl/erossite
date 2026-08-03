CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE profiles (
    user_id UUID PRIMARY KEY,
    display_name VARCHAR(60) NOT NULL,
    birth_date DATE NOT NULL,
    gender VARCHAR(50) NOT NULL,
    looking_for TEXT[] NOT NULL DEFAULT '{}',
    bio VARCHAR(500),
    zodiac_sign VARCHAR(20),
    occupation VARCHAR(120),
    education VARCHAR(160),
    free_time VARCHAR(300),
    city VARCHAR(120),
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    profile_completion SMALLINT NOT NULL DEFAULT 20 CHECK (profile_completion BETWEEN 0 AND 100),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paused', 'suspended', 'deleted')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (birth_date <= CURRENT_DATE - INTERVAL '18 years'),
    CHECK (latitude IS NULL OR latitude BETWEEN -90 AND 90),
    CHECK (longitude IS NULL OR longitude BETWEEN -180 AND 180)
);

CREATE TABLE profile_photos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    storage_path TEXT NOT NULL,
    position SMALLINT NOT NULL CHECK (position BETWEEN 1 AND 6),
    moderation_status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (moderation_status IN ('pending', 'approved', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, position),
    UNIQUE (user_id, storage_path)
);

CREATE TABLE interests (
    id SMALLSERIAL PRIMARY KEY,
    slug VARCHAR(60) NOT NULL UNIQUE,
    label VARCHAR(80) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE user_interests (
    user_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    interest_id SMALLINT NOT NULL REFERENCES interests(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, interest_id)
);

CREATE TABLE preferences (
    user_id UUID PRIMARY KEY REFERENCES profiles(user_id) ON DELETE CASCADE,
    interested_in TEXT[] NOT NULL DEFAULT '{}',
    minimum_age SMALLINT NOT NULL DEFAULT 18 CHECK (minimum_age >= 18),
    maximum_age SMALLINT NOT NULL DEFAULT 99 CHECK (maximum_age >= minimum_age),
    maximum_distance_km SMALLINT NOT NULL DEFAULT 50 CHECK (maximum_distance_km BETWEEN 1 AND 500),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE swipes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_user_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    to_user_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    decision VARCHAR(12) NOT NULL CHECK (decision IN ('like', 'pass', 'superlike')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (from_user_id <> to_user_id),
    UNIQUE (from_user_id, to_user_id)
);

CREATE TABLE matches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_low_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    user_high_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'unmatched', 'blocked')),
    matched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at TIMESTAMPTZ,
    CHECK (user_low_id < user_high_id),
    UNIQUE (user_low_id, user_high_id)
);

CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    sender_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    content VARCHAR(2000) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at TIMESTAMPTZ
);

CREATE INDEX messages_match_created_idx ON messages(match_id, created_at DESC);

CREATE TABLE ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    reviewer_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    reviewed_user_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    respect_score SMALLINT NOT NULL CHECK (respect_score BETWEEN 0 AND 10),
    conversation_score SMALLINT NOT NULL CHECK (conversation_score BETWEEN 0 AND 10),
    authenticity_score SMALLINT NOT NULL CHECK (authenticity_score BETWEEN 0 AND 10),
    overall_score SMALLINT NOT NULL CHECK (overall_score BETWEEN 0 AND 10),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (reviewer_id <> reviewed_user_id),
    UNIQUE (match_id, reviewer_id)
);

CREATE TABLE ranking_scores (
    user_id UUID PRIMARY KEY REFERENCES profiles(user_id) ON DELETE CASCADE,
    calculated_score NUMERIC(4,2) NOT NULL DEFAULT 0 CHECK (calculated_score BETWEEN 0 AND 10),
    ranking_tier VARCHAR(20) NOT NULL DEFAULT 'new' CHECK (ranking_tier IN ('new', 'bronze', 'silver', 'gold', 'diamond')),
    ratings_count INTEGER NOT NULL DEFAULT 0 CHECK (ratings_count >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE blocks (
    blocker_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    blocked_user_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (blocker_id <> blocked_user_id),
    PRIMARY KEY (blocker_id, blocked_user_id)
);

CREATE TABLE reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reporter_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    reported_user_id UUID NOT NULL REFERENCES profiles(user_id) ON DELETE CASCADE,
    reason VARCHAR(40) NOT NULL,
    description VARCHAR(1000),
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'reviewing', 'resolved', 'dismissed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (reporter_id <> reported_user_id)
);

CREATE INDEX profiles_status_city_idx ON profiles(status, city);
CREATE INDEX swipes_to_decision_idx ON swipes(to_user_id, decision);
CREATE INDEX matches_user_low_idx ON matches(user_low_id, status);
CREATE INDEX matches_user_high_idx ON matches(user_high_id, status);
CREATE INDEX ratings_reviewed_idx ON ratings(reviewed_user_id, created_at DESC);
CREATE INDEX reports_status_created_idx ON reports(status, created_at);

INSERT INTO interests (slug, label) VALUES
    ('travel', 'Viagens'),
    ('music', 'Música'),
    ('movies', 'Filmes e séries'),
    ('sports', 'Esportes'),
    ('games', 'Jogos'),
    ('technology', 'Tecnologia'),
    ('art', 'Arte'),
    ('food', 'Gastronomia'),
    ('reading', 'Leitura'),
    ('fitness', 'Academia');

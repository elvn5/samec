-- Social layer: public profiles, posts, replies, likes, reposts, follows, notifications, view history.

-- ---- profiles ----
ALTER TABLE users
    ADD COLUMN username text,
    ADD COLUMN bio      text NOT NULL DEFAULT '',
    ADD COLUMN location text NOT NULL DEFAULT '',
    ADD COLUMN website  text NOT NULL DEFAULT '';

-- Existing accounts get a handle from their email plus a slice of their id, which keeps it unique.
UPDATE users
SET username = left(coalesce(nullif(regexp_replace(lower(split_part(email, '@', 1)), '[^a-z0-9_]', '', 'g'), ''), 'user'), 10)
               || '_' || left(replace(id::text, '-', ''), 4)
WHERE username IS NULL;

ALTER TABLE users
    ALTER COLUMN username SET NOT NULL,
    ADD CONSTRAINT users_username_format CHECK (username ~ '^[A-Za-z0-9_]{3,15}$');
CREATE UNIQUE INDEX users_username_lower_idx ON users (lower(username));

-- Rows inserted without a handle (e.g. from the admin panel) get "user_<10 hex chars of id>".
CREATE FUNCTION set_default_username() RETURNS trigger AS $$
BEGIN
    IF NEW.username IS NULL OR NEW.username = '' THEN
        NEW.username = 'user_' || left(replace(NEW.id::text, '-', ''), 10);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER users_default_username BEFORE INSERT ON users FOR EACH ROW EXECUTE FUNCTION set_default_username();

-- ---- posts ----
CREATE TABLE posts (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body        text        NOT NULL CHECK (char_length(body) BETWEEN 1 AND 280),
    -- A reply keeps existing when the post it answered is deleted.
    reply_to_id uuid REFERENCES posts (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX posts_author_created_idx ON posts (author_id, created_at DESC, id DESC);
CREATE INDEX posts_created_idx ON posts (created_at DESC, id DESC) WHERE reply_to_id IS NULL;
CREATE INDEX posts_reply_to_idx ON posts (reply_to_id, created_at) WHERE reply_to_id IS NOT NULL;

CREATE TABLE likes (
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    post_id    uuid        NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, post_id)
);
CREATE INDEX likes_post_idx ON likes (post_id);
CREATE INDEX likes_user_created_idx ON likes (user_id, created_at DESC);

CREATE TABLE reposts (
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    post_id    uuid        NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, post_id)
);
CREATE INDEX reposts_post_idx ON reposts (post_id);
CREATE INDEX reposts_user_created_idx ON reposts (user_id, created_at DESC);

CREATE TABLE follows (
    follower_id uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    followee_id uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (follower_id, followee_id),
    CHECK (follower_id <> followee_id)
);
CREATE INDEX follows_followee_idx ON follows (followee_id, created_at DESC);

-- ---- notifications ----
CREATE TABLE notifications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE, -- recipient
    actor_id   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       text        NOT NULL CHECK (kind IN ('like', 'repost', 'reply', 'mention', 'follow')),
    post_id    uuid REFERENCES posts (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at    timestamptz,
    -- Un-liking and liking again must not notify twice.
    CONSTRAINT notifications_once UNIQUE NULLS NOT DISTINCT (user_id, actor_id, kind, post_id)
);
CREATE INDEX notifications_user_created_idx ON notifications (user_id, created_at DESC, id DESC);
CREATE INDEX notifications_unread_idx ON notifications (user_id) WHERE read_at IS NULL;

-- ---- history: posts a user opened ----
CREATE TABLE post_views (
    user_id   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    post_id   uuid        NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
    viewed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, post_id)
);
CREATE INDEX post_views_user_viewed_idx ON post_views (user_id, viewed_at DESC, post_id DESC);
CREATE INDEX post_views_post_idx ON post_views (post_id);

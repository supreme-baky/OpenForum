-- Включение расширения для UUID
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Создание таблицы постов
CREATE TABLE IF NOT EXISTS posts (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    text TEXT NOT NULL,
    user_name VARCHAR(100) NOT NULL,
    user_avatar TEXT NOT NULL,
    image_url TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    last_activity TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    is_archived BOOLEAN NOT NULL DEFAULT FALSE
);

-- Создание таблицы комментариев
CREATE TABLE IF NOT EXISTS comments (
    id BIGSERIAL PRIMARY KEY,
    text TEXT NOT NULL,
    post_id BIGINT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    parent_comment_id BIGINT REFERENCES comments(id) ON DELETE CASCADE,
    user_name VARCHAR(100) NOT NULL,
    user_avatar TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Создание таблицы сессий
CREATE TABLE IF NOT EXISTS sessions (
    id BIGSERIAL PRIMARY KEY,
    token VARCHAR(255) UNIQUE NOT NULL,
    user_name VARCHAR(100) NOT NULL,
    user_avatar TEXT NOT NULL,
    custom_name VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- Создание индексов для оптимизации запросов
CREATE INDEX IF NOT EXISTS idx_posts_is_archived ON posts(is_archived);
CREATE INDEX IF NOT EXISTS idx_posts_last_activity ON posts(last_activity);
CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts(created_at);

CREATE INDEX IF NOT EXISTS idx_comments_post_id ON comments(post_id);
CREATE INDEX IF NOT EXISTS idx_comments_created_at ON comments(created_at);
CREATE INDEX IF NOT EXISTS idx_comments_parent_comment_id ON comments(parent_comment_id);

CREATE INDEX IF NOT EXISTS idx_sessions_token ON sessions(token);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);

-- Триггер для автоматического обновления last_activity при добавлении комментария
CREATE OR REPLACE FUNCTION update_post_last_activity()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE posts 
    SET last_activity = NEW.created_at 
    WHERE id = NEW.post_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Drop trigger if it exists and recreate it
DROP TRIGGER IF EXISTS trigger_update_post_last_activity ON comments;
CREATE TRIGGER trigger_update_post_last_activity
    AFTER INSERT ON comments
    FOR EACH ROW
    EXECUTE FUNCTION update_post_last_activity();

INSERT INTO posts (title, text, user_name, user_avatar, image_url, is_archived)
VALUES
('First Post', 'This is the first post in our blog.', 'Alice', 'https://example.com/avatars/alice.png', 'https://example.com/images/post1.jpg', FALSE),
('Second Post', 'Another post, a bit longer text here...', 'Bob', 'https://example.com/avatars/bob.png', '', FALSE),
('Archived Post', 'This post is archived and should not show in active feed.', 'Charlie', 'https://example.com/avatars/charlie.png', 'https://example.com/images/post2.jpg', TRUE);

-- Comments on First Post
INSERT INTO comments (text, post_id, user_name, user_avatar)
VALUES
('Great post! Thanks for sharing.', (SELECT id FROM posts WHERE title = 'First Post'), 'Dave', 'https://example.com/avatars/dave.png'),
('I totally agree with you.', (SELECT id FROM posts WHERE title = 'First Post'), 'Eve', 'https://example.com/avatars/eve.png');

-- Reply to a comment
INSERT INTO comments (text, post_id, parent_comment_id, user_name, user_avatar)
VALUES
('Glad you liked it!', 
 (SELECT id FROM posts WHERE title = 'First Post'), 
 (SELECT id FROM comments WHERE text = 'Great post! Thanks for sharing.' LIMIT 1),
 'Alice', 'https://example.com/avatars/alice.png');

-- Comment on Second Post
INSERT INTO comments (text, post_id, user_name, user_avatar)
VALUES
('Looking forward to more posts.', (SELECT id FROM posts WHERE title = 'Second Post'), 'Frank', 'https://example.com/avatars/frank.png');

-- Sample sessions with tokens
INSERT INTO sessions (token, user_name, user_avatar, custom_name, expires_at)
VALUES
('token_alice_123', 'Alice', 'https://example.com/avatars/alice.png', 'alice_session', NOW() + INTERVAL '1 week'),
('token_bob_456', 'Bob', 'https://example.com/avatars/bob.png', NULL, NOW() + INTERVAL '1 week'),
('token_charlie_789', 'Charlie', 'https://example.com/avatars/charlie.png', 'charlie_session', NOW() + INTERVAL '1 week');

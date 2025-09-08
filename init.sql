-- Clean up the database
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS sessions;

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
('First Post', 'Wubba Lubba Dub Dub! Welcome to the board.', 'Rick Sanchez', 'https://rickandmortyapi.com/api/character/avatar/1.jpeg', 'https://rickandmortyapi.com/api/character/avatar/2.jpeg', FALSE),
('Second Post', 'Aw jeez, another thread...', 'Morty Smith', 'https://rickandmortyapi.com/api/character/avatar/2.jpeg', '', FALSE),
('Archived Post', 'This thread is archived, no new comments.', 'Summer Smith', 'https://rickandmortyapi.com/api/character/avatar/3.jpeg', 'https://rickandmortyapi.com/api/character/avatar/4.jpeg', TRUE);

-- Comments on First Post
INSERT INTO comments (text, post_id, user_name, user_avatar)
VALUES
('Classic Rick!', (SELECT id FROM posts WHERE title = 'First Post'), 'Beth Smith', 'https://rickandmortyapi.com/api/character/avatar/4.jpeg'),
('Morty, stop posting weird stuff!', (SELECT id FROM posts WHERE title = 'Second Post'), 'Jerry Smith', 'https://rickandmortyapi.com/api/character/avatar/5.jpeg');

-- Reply to a comment
INSERT INTO comments (text, post_id, parent_comment_id, user_name, user_avatar)
VALUES
('I do what I want, Jerry!', 
 (SELECT id FROM posts WHERE title = 'Second Post'),
 (SELECT id FROM comments WHERE text = 'Morty, stop posting weird stuff!' LIMIT 1),
 'Morty Smith', 'https://rickandmortyapi.com/api/character/avatar/2.jpeg');

-- Sample sessions with tokens
INSERT INTO sessions (token, user_name, user_avatar, custom_name, expires_at)
VALUES
('token_rick_123', 'Rick Sanchez', 'https://rickandmortyapi.com/api/character/avatar/1.jpeg', 'rick_session', NOW() + INTERVAL '1 week'),
('token_morty_456', 'Morty Smith', 'https://rickandmortyapi.com/api/character/avatar/2.jpeg', NULL, NOW() + INTERVAL '1 week'),
('token_summer_789', 'Summer Smith', 'https://rickandmortyapi.com/api/character/avatar/3.jpeg', 'summer_session', NOW() + INTERVAL '1 week');

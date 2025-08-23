package domain

import "time"

// Post представляет основную запись на доске
type Post struct {
	ID           string    `json:"id" db:"id"`
	Title        string    `json:"title" db:"title"`
	Text         string    `json:"text" db:"text"`
	ImageURL     string    `json:"image_url,omitempty" db:"image_url"`
	AuthorID     string    `json:"author_id" db:"author_id"`
	AuthorName   string    `json:"author_name" db:"author_name"`
	AuthorAvatar string    `json:"author_avatar" db:"author_avatar"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
	IsArchived   bool      `json:"is_archived" db:"is_archived"`
	LastActivity time.Time `json:"last_activity" db:"last_activity"`
}

// Comment представляет комментарий к посту
type Comment struct {
	ID           string    `json:"id" db:"id"`
	PostID       string    `json:"post_id" db:"post_id"`
	ParentID     *string   `json:"parent_id,omitempty" db:"parent_id"` // для ответов на комментарии
	Text         string    `json:"text" db:"text"`
	AuthorID     string    `json:"author_id" db:"author_id"`
	AuthorName   string    `json:"author_name" db:"author_name"`
	AuthorAvatar string    `json:"author_avatar" db:"author_avatar"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// Session представляет пользовательскую сессию
type Session struct {
	ID            string    `json:"id" db:"id"`
	UserID        string    `json:"user_id" db:"user_id"`
	CharacterID   int       `json:"character_id" db:"character_id"`
	CharacterName string    `json:"character_name" db:"character_name"`
	AvatarURL     string    `json:"avatar_url" db:"avatar_url"`
	CustomName    *string   `json:"custom_name,omitempty" db:"custom_name"` // пользователь может изменить имя
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	ExpiresAt     time.Time `json:"expires_at" db:"expires_at"`
}

// Character представляет персонажа из Rick and Morty API
type Character struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Image   string `json:"image"`
	Status  string `json:"status"`
	Species string `json:"species"`
}

// PostWithComments представляет пост со всеми комментариями
type PostWithComments struct {
	Post     Post      `json:"post"`
	Comments []Comment `json:"comments"`
}

// CreatePostRequest представляет запрос на создание поста
type CreatePostRequest struct {
	Title    string `json:"title"`
	Text     string `json:"text"`
	Image    []byte `json:"-"` // файл изображения
	ImageExt string `json:"-"` // расширение файла
}

// CreateCommentRequest представляет запрос на создание комментария
type CreateCommentRequest struct {
	PostID   string  `json:"post_id"`
	ParentID *string `json:"parent_id,omitempty"`
	Text     string  `json:"text"`
}

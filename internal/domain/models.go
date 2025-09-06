package domain

import "time"

type Post struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	Text         string    `json:"text"`
	UserName     string    `json:"user_name"`
	UserAvatar   string    `json:"user_avatar"`
	ImageURL     string    `json:"image_url"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastActivity time.Time `json:"last_activity"`
	IsArchived   bool      `json:"is_archived"`
}

type Comment struct {
	ID              int64      `json:"id"`
	Text            string     `json:"text"`
	PostID          int64      `json:"post_id"`
	ParentCommentID *int64     `json:"parent_comment_id,omitempty"` // omit when nil
	UserName        string     `json:"user_name"`
	UserAvatar      string     `json:"user_avatar"`
	CreatedAt       time.Time  `json:"created_at"`
	Replies         []*Comment `json:"replies,omitempty"`
}

type Session struct {
	Token      string    `json:"token"`
	UserName   string    `json:"user_name"`
	UserAvatar string    `json:"user_avatar"`
	CustomName string    `json:"custom_name"`
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// name and avatar from Rick & Morty API for creating new sessions
type UserIdentity struct {
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

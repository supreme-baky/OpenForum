package domain

import "time"

type Post struct {
	ID           int64
	Title        string
	Text         string
	UserName     string
	UserAvatar   string
	ImageURL     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	LastActivity time.Time
	IsArchived   bool
}

type Comment struct {
	ID              int64
	Text            string
	PostID          string // FK reference Post id
	ParentCommentID *int64 // for replies, * makes it nil (NULL for db) to differentiate from comments (where it is nil)
	UserName        string
	UserAvatar      string
	CreatedAt       time.Time
}

type Session struct {
	Token      string // unique token for cookie storage
	UserName   string
	UserAvatar string
	CustomName string // users can change their name
	CreatedAt  time.Time
	ExpiresAt  time.Time
}

// name and avatar from Rick&MortyAPI for creating new sessions
type UserIdentity struct {
	Name      string
	AvatarURL string
}

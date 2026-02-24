package models

import "time"

type User struct {
	ID           int
	Email        string
	Username     string
	PasswordHash string
	Provider     string // "google", "github", or empty for email
	ProviderID   string
	CreatedAt    time.Time
}

type Session struct {
	ID        string
	UserID    int
	ExpiresAt time.Time
}

type Category struct {
	ID   int
	Name string
}

type Post struct {
	ID         int
	UserID     int
	Username   string
	Title      string
	Content    string
	CreatedAt  time.Time
	Categories []Category
	Likes      int
	Dislikes   int
	UserVote   int
}

type Comment struct {
	ID        int
	PostID    int
	UserID    int
	Username  string
	Content   string
	CreatedAt time.Time
	Likes     int
	Dislikes  int
	UserVote  int
}

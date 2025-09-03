package repository

import "time"

// UserID representa el identificador único de un usuario.
type UserID string

// TweetID representa el identificador único de un tweet.
type TweetID string

// Tweet contiene la información de una publicación.
type Tweet struct {
	ID        TweetID   `json:"id"`
	UserID    UserID    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

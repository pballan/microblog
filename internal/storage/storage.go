package storage

import "microblog/internal/repository"

// Storage define la interfaz para el almacenamiento de datos.
type Storage interface {
	PostTweet(tweet repository.Tweet) (repository.Tweet, error)
	Follow(followerID, userToFollowID repository.UserID) error
	GetTimeline(userID repository.UserID) ([]repository.Tweet, error)
	GetFollowerIDs(userID repository.UserID) ([]repository.UserID, error)
}

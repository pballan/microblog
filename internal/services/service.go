package services

import (
	"time"
	"microblog/internal/repository"
	"github.com/google/uuid"
)

// Service define la interfaz que nuestro servicio de negocio debe cumplir.
type Service interface {
	PostTweet(userID repository.UserID, content string) (repository.Tweet, error)
	Follow(followerID, userToFollowID repository.UserID) error
	GetTimeline(userID repository.UserID) ([]repository.Tweet, error)
}

type service struct {
	storage repository.Storage
}

// NewService crea una nueva instancia de Service.
func NewService(s repository.Storage) Service {
	return &service{storage: s}
}

// PostTweet crea un nuevo tweet.
func (s *service) PostTweet(userID repository.UserID, content string) (repository.Tweet, error) {
	tweet := repository.Tweet{
		ID:        repository.TweetID(uuid.New().String()),
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now(),
	}

	return s.storage.PostTweet(tweet)
}

// Follow sigue a un usuario.
func (s *service) Follow(followerID, userToFollowID repository.UserID) error {
	return s.storage.Follow(followerID, userToFollowID)
}

// GetTimeline obtiene el timeline de un usuario.
func (s *service) GetTimeline(userID repository.UserID) ([]repository.Tweet, error) {
	return s.storage.GetTimeline(userID)
}

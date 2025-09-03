package repository

import (
	"time"

	"github.com/google/uuid"
)

// Service define la interfaz que nuestro servicio de negocio debe cumplir.
type Service interface {
	PostTweet(userID UserID, content string) (Tweet, error)
	Follow(followerID, userToFollowID UserID) error
	GetTimeline(userID UserID) ([]Tweet, error)
}

type service struct {
	storage Storage
}

// NewService crea una nueva instancia de Service.
func NewService(s Storage) Service {
	return &service{storage: s}
}

// PostTweet crea un nuevo tweet.
func (s *service) PostTweet(userID UserID, content string) (Tweet, error) {
	tweet := Tweet{
		ID:        TweetID(uuid.New().String()),
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now(),
	}

	return s.storage.PostTweet(tweet)
}

// Follow sigue a un usuario.
func (s *service) Follow(followerID, userToFollowID UserID) error {
	return s.storage.Follow(followerID, userToFollowID)
}

// GetTimeline obtiene el timeline de un usuario.
func (s *service) GetTimeline(userID UserID) ([]Tweet, error) {
	return s.storage.GetTimeline(userID)
}

// Storage define la interfaz para el almacenamiento de datos.
type Storage interface {
	PostTweet(tweet Tweet) (Tweet, error)
	Follow(followerID, userToFollowID UserID) error
	GetTimeline(userID UserID) ([]Tweet, error)
}
package inmemory

import (
	"sort"
	"sync"

	"microblog/internal/repository"
)

// InMemoryStorage implementa la interfaz de almacenamiento en memoria.
type InMemoryStorage struct {
	mu       sync.RWMutex
	tweets   map[repository.TweetID]repository.Tweet
	follows  map[repository.UserID][]repository.UserID
	nextTweetID int
}

// NewInMemoryStorage crea una nueva instancia de InMemoryStorage.
func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		tweets:  make(map[repository.TweetID]repository.Tweet),
		follows: make(map[repository.UserID][]repository.UserID),
	}
}

// PostTweet guarda un nuevo tweet.
func (s *InMemoryStorage) PostTweet(tweet repository.Tweet) (repository.Tweet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextTweetID++
	tweet.ID = repository.TweetID(s.nextTweetID)
	s.tweets[tweet.ID] = tweet

	return tweet, nil
}

// Follow marca a un usuario como seguidor de otro.
func (s *InMemoryStorage) Follow(followerID, userToFollowID repository.UserID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.follows[followerID] = append(s.follows[followerID], userToFollowID)

	return nil
}

// GetTimeline obtiene los tweets de los usuarios que sigue un usuario.
func (s *InMemoryStorage) GetTimeline(userID repository.UserID) ([]repository.Tweet, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var timeline []repository.Tweet
	followedUsers := s.follows[userID]

	for _, tweet := range s.tweets {
		for _, followedUser := range followedUsers {
			if tweet.UserID == followedUser {
				timeline = append(timeline, tweet)
			}
		}
	}

	// Ordenar tweets por fecha de creación (simulado con el ID del tweet)
	sort.Slice(timeline, func(i, j int) bool {
		return timeline[i].ID > timeline[j].ID
	})

	return timeline, nil
}

// GetFollowerIDs devuelve los IDs de los seguidores de un usuario.
func (s *InMemoryStorage) GetFollowerIDs(userID repository.UserID) ([]repository.UserID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.follows[userID], nil
}

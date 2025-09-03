package repository

import (
	"sort"
	"sync"
)

// Repository simula una base de datos en memoria optimizada para lecturas.
// Utiliza la estrategia "Fan-out on Write".
type Repository struct {
	mu sync.RWMutex

	// tweets almacena todos los tweets por su ID.
	tweets map[TweetID]Tweet

	// userTweets almacena los IDs de los tweets por usuario.
	userTweets map[UserID][]TweetID

	// followers almacena quién sigue a quién.
	// key: UserID, value: set de UserID de sus seguidores.
	followers map[UserID]map[UserID]struct{}

	// following almacena a quién sigue un usuario.
	// key: UserID, value: set de UserID a los que sigue.
	following map[UserID]map[UserID]struct{}

	// timelines almacena el timeline de cada usuario.
	// key: UserID, value: lista de Tweets (no solo IDs para optimizar la lectura).
	timelines map[UserID][]Tweet
}

// NewRepository crea una nueva instancia del repositorio en memoria.
func NewRepository() *Repository {
	return &Repository{
		tweets:     make(map[TweetID]Tweet),
		userTweets: make(map[UserID][]TweetID),
		followers:  make(map[UserID]map[UserID]struct{}),
		following:  make(map[UserID]map[UserID]struct{}),
		timelines:  make(map[UserID][]Tweet),
	}
}

// SaveTweet guarda un tweet y realiza el "fan-out" a los timelines de los seguidores.
func (r *Repository) SaveTweet(tweet Tweet) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Guardar el tweet
	r.tweets[tweet.ID] = tweet
	r.userTweets[tweet.UserID] = append(r.userTweets[tweet.UserID], tweet.ID)

	// Fan-out on Write: Distribuir el tweet a los timelines de los seguidores.
	// Primero, añadir al timeline del propio autor.
	r.timelines[tweet.UserID] = append(r.timelines[tweet.UserID], tweet)

	// Luego, a los seguidores.
	if followersOfAuthor, ok := r.followers[tweet.UserID]; ok {
		for followerID := range followersOfAuthor {
			r.timelines[followerID] = append(r.timelines[followerID], tweet)
		}
	}

	return nil
}

// AddFollower registra que 'followerID' ahora sigue a 'userID'.
func (r *Repository) AddFollower(userID, followerID UserID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Inicializar mapas si no existen
	if _, ok := r.followers[userID]; !ok {
		r.followers[userID] = make(map[UserID]struct{})
	}
	if _, ok := r.following[followerID]; !ok {
		r.following[followerID] = make(map[UserID]struct{})
	}

	r.followers[userID][followerID] = struct{}{}
	r.following[followerID][userID] = struct{}{}

	return nil
}

// GetTimelineForUser recupera el timeline pre-calculado para un usuario.
// Esta operación es muy rápida.
func (r *Repository) GetTimelineForUser(userID UserID) ([]Tweet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// La lectura es simple y directa.
	timeline, ok := r.timelines[userID]
	if !ok {
		return []Tweet{}, nil // Devuelve un slice vacío si no hay timeline.
	}

	// Copiamos para evitar race conditions si el slice es modificado externamente.
	timelineCopy := make([]Tweet, len(timeline))
	copy(timelineCopy, timeline)

	// Ordenar por fecha de creación descendente.
	sort.Slice(timelineCopy, func(i, j int) bool {
		return timelineCopy[i].CreatedAt.After(timelineCopy[j].CreatedAt)
	})

	return timelineCopy, nil
}

// GetFollowers devuelve los seguidores de un usuario.
func (r *Repository) GetFollowers(userID UserID) ([]UserID, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	followerMap, ok := r.followers[userID]
	if !ok {
		return []UserID{}, nil
	}

	followers := make([]UserID, 0, len(followerMap))
	for id := range followerMap {
		followers = append(followers, id)
	}
	return followers, nil
}

package repository

import (
	"sort"
	"sync"
)

type Repository struct {
	mu sync.RWMutex

	tweets map[TweetID]Tweet

	userTweets map[UserID][]TweetID

	followers map[UserID]map[UserID]struct{}

	following map[UserID]map[UserID]struct{}

	timelines map[UserID][]Tweet
}

func NewRepository() *Repository {
	return &Repository{
		tweets:     make(map[TweetID]Tweet),
		userTweets: make(map[UserID][]TweetID),
		followers:  make(map[UserID]map[UserID]struct{}),
		following:  make(map[UserID]map[UserID]struct{}),
		timelines:  make(map[UserID][]Tweet),
	}
}

func (r *Repository) SaveTweet(tweet Tweet) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.tweets[tweet.ID] = tweet
	r.userTweets[tweet.UserID] = append(r.userTweets[tweet.UserID], tweet.ID)

	r.timelines[tweet.UserID] = append(r.timelines[tweet.UserID], tweet)

	if followersOfAuthor, ok := r.followers[tweet.UserID]; ok {
		for followerID := range followersOfAuthor {
			r.timelines[followerID] = append(r.timelines[followerID], tweet)
		}
	}

	return nil
}

func (r *Repository) AddFollower(userID, followerID UserID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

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

func (r *Repository) GetTimelineForUser(userID UserID) ([]Tweet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	timeline, ok := r.timelines[userID]
	if !ok {
		return []Tweet{}, nil 
	}

	timelineCopy := make([]Tweet, len(timeline))
	copy(timelineCopy, timeline)

	sort.Slice(timelineCopy, func(i, j int) bool {
		return timelineCopy[i].CreatedAt.After(timelineCopy[j].CreatedAt)
	})

	return timelineCopy, nil
}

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

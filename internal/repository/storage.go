package repository

// Storage define la interfaz para el almacenamiento de datos.
type Storage interface {
	PostTweet(tweet Tweet) (Tweet, error)
	Follow(followerID, userToFollowID UserID) error
	GetTimeline(userID UserID) ([]Tweet, error)
	GetFollowerIDs(userID UserID) ([]UserID, error)
}

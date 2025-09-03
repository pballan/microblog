package api

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine, h *Handlers) *gin.Engine {
	r.POST("/tweets", h.PostTweetHandler)
	r.GET("/timeline", h.GetTimelineHandler)
	r.POST("/users/:userID/follow", h.FollowUserHandler)
	return r
}

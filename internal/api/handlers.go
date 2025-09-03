package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"microblog/internal/repository"
)

// Handlers encapsula las dependencias para los manejadores HTTP.
type Handlers struct {
	service repository.Service
}

// NewHandlers crea una nueva instancia de Handlers.
func NewHandlers(s repository.Service) *Handlers {
	return &Handlers{service: s}
}

// getUserIDFromHeader extrae el ID de usuario del header.
// Asumimos que el usuario siempre es válido.
func getUserIDFromHeader(c *gin.Context) repository.UserID {
	return repository.UserID(c.GetHeader("X-User-ID"))
}

// PostTweetHandler maneja la creación de un nuevo tweet.
func (h *Handlers) PostTweetHandler(c *gin.Context) {
	userID := getUserIDFromHeader(c)
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Header X-User-ID es requerido"})
		return
	}

	var reqBody struct {
		Content string `json:"content"`
	}

	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cuerpo de la petición inválido"})
		return
	}

	tweet, err := h.service.PostTweet(userID, reqBody.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, tweet)
}

// FollowUserHandler maneja la acción de seguir a un usuario.
func (h *Handlers) FollowUserHandler(c *gin.Context) {
	followerID := getUserIDFromHeader(c)
	if followerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Header X-User-ID es requerido"})
		return
	}

	userToFollowID := repository.UserID(c.Param("userID"))
	if userToFollowID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El ID del usuario a seguir es requerido en la URL"})
		return
	}

	if err := h.service.Follow(followerID, userToFollowID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetTimelineHandler maneja la obtención del timeline de un usuario.
func (h *Handlers) GetTimelineHandler(c *gin.Context) {
	userID := getUserIDFromHeader(c)
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Header X-User-ID es requerido"})
		return
	}

	timeline, err := h.service.GetTimeline(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, timeline)
}

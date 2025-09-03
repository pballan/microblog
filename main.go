package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"microblog/internal/api"
	"microblog/internal/repository/inmemory"
	"microblog/internal/services"
)

func main() {
	// Initialize dependencies
	storage := inmemory.NewInMemoryStorage()
	service := services.NewService(storage)
	h := api.NewHandlers(service)

	// Setup router with dependencies
	r := gin.Default()
	api.SetupRouter(r, h) // Pass handlers to SetupRouter

	// Start server
	log.Println("Starting server on :8081")
	if err := r.Run(":8081"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}

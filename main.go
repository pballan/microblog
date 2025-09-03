package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"microblog/internal/api"
	"microblog/internal/repository"
	"microblog/internal/storage/inmemory"
)

func main() {
	// Initialize dependencies
	storage := inmemory.NewInMemoryStorage()
	service := repository.NewService(storage)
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
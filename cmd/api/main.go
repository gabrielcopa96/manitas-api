package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/gabrielcopa96/manitas-api/internal/handler"
)

func main() {
	r := gin.Default()

	r.GET("/health", handler.Health)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"log"

	"chat-backend/internal/config"
	"chat-backend/internal/database"
	"chat-backend/internal/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()
	db := database.Connect(cfg)
	defer database.Disconnect()

	gin.SetMode(gin.DebugMode)
	r := routes.Setup(cfg, db)

	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

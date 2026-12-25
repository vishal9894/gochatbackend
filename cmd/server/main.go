package main

import (
	"log"
	"os"
	"path/filepath"

	"chat-backend/internal/config"
	"chat-backend/internal/database"
	"chat-backend/internal/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func loadEnv() {
	wd, _ := os.Getwd()
	log.Printf("Working directory: %s", wd)

	// Search for .env going up from current directory
	dir := wd
	for i := 0; i < 5; i++ {
		envPath := filepath.Join(dir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			if err := godotenv.Load(envPath); err == nil {
				log.Printf("Loaded .env from: %s", envPath)
				return
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	// Also try relative to the executable
	exe, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exe)
		for i := 0; i < 5; i++ {
			envPath := filepath.Join(exeDir, ".env")
			if _, err := os.Stat(envPath); err == nil {
				if err := godotenv.Load(envPath); err == nil {
					log.Printf("Loaded .env from: %s", envPath)
					return
				}
			}
			parent := filepath.Dir(exeDir)
			if parent == exeDir {
				break
			}
			exeDir = parent
		}
	}

	log.Println("No .env file found, using environment variables")
}

func main() {
	loadEnv()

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

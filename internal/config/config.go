package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	MongoURI         string
	MongoDB          string
	JWTSecret        string
	JWTExpiration    time.Duration
	Port             string
	ClientURL        string
}

func Load() *Config {
	mongoURI := getEnv("MONGO_URI", "")
	if mongoURI == "" {
		log.Fatal("MONGO_URI is missing in environment variables. Check your .env file.")
	}
	if !strings.HasPrefix(mongoURI, "mongodb://") && !strings.HasPrefix(mongoURI, "mongodb+srv://") {
		log.Fatalf("Invalid MONGO_URI: must start with 'mongodb://' or 'mongodb+srv://', got: %s", mongoURI)
	}

	return &Config{
		MongoURI:        mongoURI,
		MongoDB:         getEnv("MONGO_DB", "chatapp"),
		JWTSecret:       getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		JWTExpiration:   time.Duration(getEnvInt("JWT_EXPIRATION_HOURS", 72)) * time.Hour,
		Port:            getEnv("PORT", "8080"),
		ClientURL:       getEnv("CLIENT_URL", "http://localhost:3000"),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

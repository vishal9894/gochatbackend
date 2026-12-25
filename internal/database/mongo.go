
package database

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"chat-backend/internal/config"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

func Connect(cfg *config.Config) *mongo.Database {
	if cfg == nil {
		log.Fatal("Database config is nil")
	}

	mongoURI := strings.TrimSpace(cfg.MongoURI)

	if mongoURI == "" {
		log.Fatal("MONGO_URI is missing in environment variables")
	}

	if !strings.HasPrefix(mongoURI, "mongodb://") &&
		!strings.HasPrefix(mongoURI, "mongodb+srv://") {
		log.Fatal("Invalid MongoDB URI. Must start with mongodb:// or mongodb+srv://")
	}

	if strings.TrimSpace(cfg.MongoDB) == "" {
		log.Fatal("MONGO_DB is missing in environment variables")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	clientOpts := options.Client().ApplyURI(mongoURI)

	var err error

	Client, err = mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Fatal("MongoDB connection error: ", err)
	}

	if err = Client.Ping(ctx, nil); err != nil {
		_ = Client.Disconnect(context.Background())
		log.Fatal("MongoDB ping error: ", err)
	}

	db := Client.Database(cfg.MongoDB)

	// Create unique email index
	_, err = db.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "email", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Fatal("Failed to create email index: ", err)
	}

	// Create unique username index
	_, err = db.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "username", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Fatal("Failed to create username index: ", err)
	}

	log.Println("Connected to MongoDB successfully")
	log.Println("Database:", cfg.MongoDB)
	log.Println("MongoDB indexes created successfully")

	return db
}

func Disconnect() {
	if Client != nil {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := Client.Disconnect(ctx); err != nil {
			log.Println("MongoDB disconnect error:", err)
		} else {
			log.Println("MongoDB disconnected successfully")
		}
	}
}

// Optional helper for checking database connectivity
func Ping() error {
	if Client == nil {
		return fmt.Errorf("MongoDB client is not initialized")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	return Client.Ping(ctx, nil)
}

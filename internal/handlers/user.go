package handlers

import (
	"context"
	"log"
	"net/http"
	"time"

	"chat-backend/internal/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserHandler struct {
	users *mongo.Collection
}

func NewUserHandler(db *mongo.Database) *UserHandler {
	return &UserHandler{users: db.Collection("users")}
}

func (h *UserHandler) List(c *gin.Context) {
	ctx := context.Background()
	cursor, err := h.users.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}
	defer cursor.Close(ctx)

	var users []models.UserResponse
	for cursor.Next(ctx) {
		var u models.User
		if err := cursor.Decode(&u); err != nil {
			continue
		}
		users = append(users, models.UserResponse{
			ID:        u.ID.Hex(),
			Username:  u.Username,
			Email:     u.Email,
			AvatarURL: u.AvatarURL,
			PublicKey: u.PublicKey,
		})
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *UserHandler) Get(c *gin.Context) {
	id := c.Param("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx := context.Background()
	var u models.User
	if err := h.users.FindOne(ctx, bson.M{"_id": oid}).Decode(&u); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, models.UserResponse{
		ID:        u.ID.Hex(),
		Username:  u.Username,
		Email:     u.Email,
		AvatarURL: u.AvatarURL,
		PublicKey: u.PublicKey,
	})
}

func (h *UserHandler) UpdatePublicKey(c *gin.Context) {
	var body struct {
		PublicKey           string `json:"public_key" binding:"required"`
		EncryptedPrivateKey string `json:"encrypted_private_key"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	userID, exists := c.Get("user_id")
	uidStr, ok := userID.(string)
	if !exists || !ok || uidStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}
	oid, err := primitive.ObjectIDFromHex(uidStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	updateFields := bson.M{
		"public_key": body.PublicKey,
		"updated_at": time.Now(),
	}
	if body.EncryptedPrivateKey != "" {
		updateFields["encrypted_private_key"] = body.EncryptedPrivateKey
	}
	ctx := context.Background()
	_, err = h.users.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$set": updateFields})
	if err != nil {
		log.Println("UpdatePublicKey UpdateOne error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update public key"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

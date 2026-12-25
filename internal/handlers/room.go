package handlers

import (
	"context"
	"net/http"
	"time"

	"chat-backend/internal/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type RoomHandler struct {
	rooms   *mongo.Collection
	messages *mongo.Collection
}

func NewRoomHandler(db *mongo.Database) *RoomHandler {
	return &RoomHandler{
		rooms:    db.Collection("rooms"),
		messages: db.Collection("messages"),
	}
}

type createRoomRequest struct {
	Name        string   `json:"name"`
	Type        string   `json:"type" binding:"required,oneof=direct group"`
	Participants []string `json:"participants"`
}

func (h *RoomHandler) Create(c *gin.Context) {
	var req createRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}
	userID, err := primitive.ObjectIDFromHex(userIDRaw.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx := context.Background()
	now := time.Now()

	var participantIDs []primitive.ObjectID
	participantIDs = append(participantIDs, userID)
	for _, p := range req.Participants {
		oid, err := primitive.ObjectIDFromHex(p)
		if err != nil {
			continue
		}

		participantIDs = append(participantIDs, oid)
	}

	roomName := req.Name
	if roomName == "" && req.Type == "direct" {
		// Generate a name from the other participant
		var otherName string
		for _, p := range req.Participants {
			oid, err := primitive.ObjectIDFromHex(p)
			if err != nil {
				continue
			}
			var other models.User
			if err := h.messages.Database().Collection("users").FindOne(ctx, bson.M{"_id": oid}).Decode(&other); err == nil {
				otherName = other.Username
				break
			}
		}
		if otherName == "" {
			otherName = "User"
		}
		roomName = "Direct with " + otherName
	}

	room := models.Room{
		Name:         roomName,
		Type:         req.Type,
		Participants: participantIDs,
		CreatedBy:    userID,
		LastMessageAt: now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	res, err := h.rooms.InsertOne(ctx, room)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create room"})
		return
	}

	oid, _ := res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, models.RoomResponse{
		ID:             oid.Hex(),
		Name:           room.Name,
		Type:           room.Type,
		Participants:   oidSliceToStrings(participantIDs),
		CreatedBy:      userID.Hex(),
		AvatarURL:      room.AvatarURL,
		LastMessageAt:  room.LastMessageAt,
		CreatedAt:      room.CreatedAt,
	})
}

func (h *RoomHandler) List(c *gin.Context) {
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}
	userID, err := primitive.ObjectIDFromHex(userIDRaw.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx := context.Background()
	cursor, err := h.rooms.Find(ctx, bson.M{"participants": userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch rooms"})
		return
	}
	defer cursor.Close(ctx)

	var rooms []models.RoomResponse
	for cursor.Next(ctx) {
		var r models.Room
		if err := cursor.Decode(&r); err != nil {
			continue
		}
		rooms = append(rooms, models.RoomResponse{
			ID:             r.ID.Hex(),
			Name:           r.Name,
			Type:           r.Type,
			Participants:   oidSliceToStrings(r.Participants),
			CreatedBy:      r.CreatedBy.Hex(),
			AvatarURL:      r.AvatarURL,
			LastMessageAt:  r.LastMessageAt,
			CreatedAt:      r.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"rooms": rooms})
}

func (h *RoomHandler) Get(c *gin.Context) {
	id := c.Param("roomId")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
		return
	}

	ctx := context.Background()
	var r models.Room
	if err := h.rooms.FindOne(ctx, bson.M{"_id": oid}).Decode(&r); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	c.JSON(http.StatusOK, models.RoomResponse{
		ID:             r.ID.Hex(),
		Name:           r.Name,
		Type:           r.Type,
		Participants:   oidSliceToStrings(r.Participants),
		CreatedBy:      r.CreatedBy.Hex(),
		AvatarURL:      r.AvatarURL,
		LastMessageAt:  r.LastMessageAt,
		CreatedAt:      r.CreatedAt,
	})
}

func oidSliceToStrings(ids []primitive.ObjectID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.Hex())
	}
	return out
}

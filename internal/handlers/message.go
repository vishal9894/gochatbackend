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
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MessageHandler struct {
	rooms    *mongo.Collection
	messages *mongo.Collection
}

func NewMessageHandler(db *mongo.Database) *MessageHandler {
	return &MessageHandler{
		rooms:    db.Collection("rooms"),
		messages: db.Collection("messages"),
	}
}

type sendMessageRequest struct {
	Content        string `json:"content" binding:"required,min=1,max=16000"`
	Type           string `json:"type" binding:"required,oneof=text image system"`
	ParentMessageID string `json:"parent_message_id,omitempty"`
}

func (h *MessageHandler) Send(c *gin.Context) {
	roomIDStr := c.Param("roomId")
	roomID, err := primitive.ObjectIDFromHex(roomIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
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

	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Background()
	now := time.Now()

	var sender models.User
	if err := h.messages.Database().Collection("users").FindOne(ctx, bson.M{"_id": userID}).Decode(&sender); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sender not found"})
		return
	}

	var parentMsgID *primitive.ObjectID
	var parentContent, parentSenderName string
	if req.ParentMessageID != "" {
		pid, err := primitive.ObjectIDFromHex(req.ParentMessageID)
		if err == nil {
			parentMsgID = &pid
			var parent models.Message
			if err := h.messages.FindOne(ctx, bson.M{"_id": pid}).Decode(&parent); err == nil {
				parentContent = parent.Content
				parentSenderName = parent.SenderName
			}
		}
	}

	msg := models.Message{
		RoomID:         roomID,
		SenderID:       userID,
		SenderName:     sender.Username,
		Content:        req.Content,
		Type:           req.Type,
		ParentMessageID: parentMsgID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	res, err := h.messages.InsertOne(ctx, msg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send message"})
		return
	}

	msgID, _ := res.InsertedID.(primitive.ObjectID)

	_, _ = h.rooms.UpdateOne(ctx,
		bson.M{"_id": roomID},
		bson.M{"$set": bson.M{"last_message_at": now, "updated_at": now}},
	)

	c.JSON(http.StatusCreated, models.MessageResponse{
		ID:                msgID.Hex(),
		RoomID:            roomID.Hex(),
		SenderID:          userID.Hex(),
		SenderName:        sender.Username,
		Content:           msg.Content,
		Type:              msg.Type,
		ParentMessageID:   req.ParentMessageID,
		ParentContent:     parentContent,
		ParentSenderName:  parentSenderName,
		CreatedAt:         msg.CreatedAt,
	})
}

func (h *MessageHandler) List(c *gin.Context) {
	roomIDStr := c.Param("roomId")
	roomID, err := primitive.ObjectIDFromHex(roomIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
		return
	}

	limit := 50
	before := c.Query("before")

	ctx := context.Background()
	filter := bson.M{"room_id": roomID, "deleted_at": nil}
	if before != "" {
		t, err := time.Parse(time.RFC3339, before)
		if err == nil {
			filter["created_at"] = bson.M{"$lt": t}
		}
	}

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(int64(limit))
	cursor, err := h.messages.Find(ctx, filter, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch messages"})
		return
	}
	defer cursor.Close(ctx)

	var msgs []models.Message
	for cursor.Next(ctx) {
		var m models.Message
		if err := cursor.Decode(&m); err != nil {
			continue
		}
		msgs = append(msgs, m)
	}

	responses := make([]models.MessageResponse, 0, len(msgs))
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]
		resp := models.MessageResponse{
			ID:           m.ID.Hex(),
			RoomID:       m.RoomID.Hex(),
			SenderID:     m.SenderID.Hex(),
			SenderName:   m.SenderName,
			Content:      m.Content,
			Type:         m.Type,
			ReadBy:       oidSliceToStrings(m.ReadBy),
			DeletedAt:    m.DeletedAt,
			CreatedAt:    m.CreatedAt,
			UpdatedAt:    m.UpdatedAt,
		}
		if m.ParentMessageID != nil {
			resp.ParentMessageID = m.ParentMessageID.Hex()
			var parent models.Message
			if err := h.messages.FindOne(ctx, bson.M{"_id": *m.ParentMessageID}).Decode(&parent); err == nil {
				resp.ParentContent = parent.Content
				resp.ParentSenderName = parent.SenderName
			}
		}
		responses = append(responses, resp)
	}

	c.JSON(http.StatusOK, gin.H{"messages": responses})
}

func (h *MessageHandler) Delete(c *gin.Context) {
	roomIDStr := c.Param("roomId")
	messageIDStr := c.Param("messageId")

	roomID, err := primitive.ObjectIDFromHex(roomIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
		return
	}
	messageID, err := primitive.ObjectIDFromHex(messageIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message ID"})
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

	var msg models.Message
	if err := h.messages.FindOne(ctx, bson.M{"_id": messageID, "room_id": roomID}).Decode(&msg); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Message not found"})
		return
	}

	if msg.SenderID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only delete your own messages"})
		return
	}

	_, err = h.messages.UpdateOne(ctx,
		bson.M{"_id": messageID},
		bson.M{"$set": bson.M{"deleted_at": &now, "updated_at": now, "content": "This message was deleted"}},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Message deleted"})
}

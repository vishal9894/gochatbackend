package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Room struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	Type      string             `bson:"type" json:"type"` // "direct" or "group"
	Participants []primitive.ObjectID `bson:"participants" json:"participants"`
	CreatedBy primitive.ObjectID `bson:"created_by" json:"created_by"`
	AvatarURL string             `bson:"avatar_url,omitempty" json:"avatar_url,omitempty"`
	LastMessageAt time.Time      `bson:"last_message_at" json:"last_message_at"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

type RoomResponse struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Type           string   `json:"type"`
	Participants   []string `json:"participants"`
	CreatedBy      string   `json:"created_by"`
	AvatarURL      string   `json:"avatar_url,omitempty"`
	LastMessageAt  time.Time `json:"last_message_at"`
	CreatedAt      time.Time `json:"created_at"`
}

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Message struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	RoomID            primitive.ObjectID `bson:"room_id" json:"room_id"`
	SenderID          primitive.ObjectID `bson:"sender_id" json:"sender_id"`
	SenderName        string             `bson:"sender_name,omitempty" json:"sender_name,omitempty"`
	Content           string             `bson:"content" json:"content" validate:"required,min=1,max=16000"`
	Type              string             `bson:"type" json:"type"`
	ParentMessageID   *primitive.ObjectID `bson:"parent_message_id,omitempty" json:"parent_message_id,omitempty"`
	ReadBy            []primitive.ObjectID `bson:"read_by,omitempty" json:"read_by,omitempty"`
	DeletedAt         *time.Time          `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	CreatedAt         time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time           `bson:"updated_at" json:"updated_at"`
}

type MessageResponse struct {
	ID                string     `json:"id"`
	RoomID            string     `json:"room_id"`
	SenderID          string     `json:"sender_id"`
	SenderName        string     `json:"sender_name,omitempty"`
	Content           string     `json:"content"`
	Type              string     `json:"type"`
	ParentMessageID   string     `json:"parent_message_id,omitempty"`
	ParentContent     string     `json:"parent_content,omitempty"`
	ParentSenderName  string     `json:"parent_sender_name,omitempty"`
	ReadBy            []string   `json:"read_by,omitempty"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID                  primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username            string             `bson:"username" json:"username" validate:"required,min=3,max=30"`
	Email               string             `bson:"email" json:"email" validate:"required,email"`
	Password            string             `bson:"password" json:"-"`
	AvatarURL           string             `bson:"avatar_url,omitempty" json:"avatar_url,omitempty"`
	PublicKey           string             `bson:"public_key,omitempty" json:"public_key,omitempty"`
	EncryptedPrivateKey string             `bson:"encrypted_private_key,omitempty" json:"encrypted_private_key,omitempty"`
	CreatedAt           time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt           time.Time          `bson:"updated_at" json:"updated_at"`
}

type UserResponse struct {
	ID                  string `json:"id"`
	Username            string `json:"username"`
	Email               string `json:"email"`
	AvatarURL           string `json:"avatar_url,omitempty"`
	PublicKey           string `json:"public_key,omitempty"`
	EncryptedPrivateKey string `json:"encrypted_private_key,omitempty"`
}

package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Notification struct {
	ID         primitive.ObjectID  `bson:"_id,omitempty" json:"_id,omitempty"`
	UserID     primitive.ObjectID  `bson:"user_id" json:"user_id"`                      // receiver
	SenderID   *primitive.ObjectID `bson:"sender_id,omitempty" json:"sender_id,omitempty"` // who triggered it
	Type       string              `bson:"type" json:"type"`                            // like, comment, mention, system, otp, payment
	EntityID   *primitive.ObjectID `bson:"entity_id,omitempty" json:"entity_id,omitempty"`
	Message    string              `bson:"message" json:"message"`
	Channel    string              `bson:"channel" json:"channel"`                      // in-app, email, sms
	IsRead     bool                `bson:"is_read" json:"is_read"`
	CreatedAt  time.Time           `bson:"created_at" json:"created_at"`
	ExpiresAt  *time.Time          `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
}
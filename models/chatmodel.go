package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Message struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	CommunityID primitive.ObjectID `bson:"community_id" json:"community_id"`
	SenderID    primitive.ObjectID `bson:"sender_id" json:"sender_id"`
	SenderName  string             `bson:"sender_name,omitempty" json:"sender_name,omitempty"`
	SenderAvatar string            `bson:"sender_avatar,omitempty" json:"sender_avatar,omitempty"`
	Body        string             `bson:"body" json:"body"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
}
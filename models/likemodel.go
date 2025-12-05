package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Specialized Like model (we’ll add full Reactions later)
type Like struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Target   string             `bson:"target" json:"target"`     // "post" | "comment"
	TargetID primitive.ObjectID `bson:"target_id" json:"targetId"`
	UserID   primitive.ObjectID `bson:"user_id" json:"userId"`
	CreatedAt time.Time         `bson:"created_at" json:"createdAt"`
}

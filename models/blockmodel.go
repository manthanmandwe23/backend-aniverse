// models/block.go
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Block struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Blocker   primitive.ObjectID `bson:"blocker" json:"blocker"` // who blocked
	Blocked   primitive.ObjectID `bson:"blocked" json:"blocked"` // who was blocked
	CreatedAt time.Time          `bson:"created_at" json:"createdAt"`
}

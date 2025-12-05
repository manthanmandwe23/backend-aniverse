package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Community model represents anime-based or fan-created discussion spaces.
type Community struct {
	ID          primitive.ObjectID   `bson:"_id,omitempty" json:"id,omitempty"`
	Name        string               `bson:"name" json:"name"`
	Description string               `bson:"description" json:"description"`
	Tags        []string             `bson:"tags,omitempty" json:"tags,omitempty"`
	AnimeID     *primitive.ObjectID  `bson:"anime_id,omitempty" json:"anime_id,omitempty"` // optional link to an
	CreatedBy   primitive.ObjectID   `bson:"created_by" json:"created_by"`
	Members     []primitive.ObjectID `bson:"members,omitempty" json:"members,omitempty"`
	MemberCount int64                `bson:"member_count" json:"member_count"`
	IsPrivate   bool                 `bson:"is_private" json:"is_private"`
	IsFeatured  bool                 `bson:"is_featured" json:"is_featured"`
	CreatedAt   time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt   *time.Time           `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}
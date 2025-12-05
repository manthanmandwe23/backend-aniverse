package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Comment struct {
	ID        primitive.ObjectID  `bson:"_id,omitempty" json:"_id,omitempty"`
	PostID    primitive.ObjectID  `bson:"post_id" json:"post_id"`
	AuthorID  primitive.ObjectID  `bson:"author_id" json:"author_id"`
	Body      string              `bson:"body" json:"body"`
	ParentID  *primitive.ObjectID `bson:"parent_id,omitempty" json:"parent_id,omitempty"` // reply to another comment
	IsActive  bool                `bson:"is_active,omitempty" json:"is_active,omitempty"`  // soft delete
	LikeCount int                 `bson:"like_count,omitempty" json:"like_count,omitempty"`
	CreatedAt time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt *time.Time          `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
	Edited    bool                `bson:"edited,omitempty" json:"edited,omitempty"`
}

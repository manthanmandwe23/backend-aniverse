package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Poll struct {
	ID         primitive.ObjectID  `bson:"_id,omitempty" json:"_id"`
	Question   string              `bson:"question" json:"question"`
	Options    []string            `bson:"options" json:"options"`
	VoteCounts []int               `bson:"vote_counts" json:"vote_counts"`
	CreatedBy  primitive.ObjectID  `bson:"created_by" json:"created_by"`
	Scope      string              `bson:"scope,omitempty" json:"scope,omitempty"`
	ScopeID    *primitive.ObjectID `bson:"scope_id,omitempty" json:"scope_id,omitempty"`
	IsActive   bool                `bson:"is_active" json:"is_active"`
	CreatedAt  time.Time           `bson:"created_at" json:"created_at"`
	ExpiresAt  *time.Time          `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
	TotalVotes int                 `bson:"total_votes,omitempty" json:"total_votes,omitempty"`
}

type Vote struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	PollID    primitive.ObjectID `bson:"poll_id" json:"poll_id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	OptionID  int                `bson:"option_id" json:"option_id"`
	VotedAt   time.Time          `bson:"voted_at" json:"voted_at"`
}





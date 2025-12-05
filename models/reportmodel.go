package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Report struct {
	ID          primitive.ObjectID  `bson:"_id,omitempty" json:"id,omitempty"`
	ReporterID  primitive.ObjectID  `bson:"reporter_id" json:"reporter_id"`
	TargetID    primitive.ObjectID  `bson:"target_id" json:"target_id"`
	TargetType  string              `bson:"target_type" json:"target_type"` // post, comment, user
	Reason      string              `bson:"reason" json:"reason"`
	Status      string              `bson:"status" json:"status"`           // pending, reviewed, rejected
	CreatedAt   time.Time           `bson:"created_at" json:"created_at"`
	ReviewedAt  *time.Time          `bson:"reviewed_at,omitempty" json:"reviewed_at,omitempty"`
	ReviewedBy  *primitive.ObjectID `bson:"reviewed_by,omitempty" json:"reviewed_by,omitempty"`
}

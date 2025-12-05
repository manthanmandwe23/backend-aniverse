package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Anime struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"  json:"id,omitempty"`
	Title        string             `bson:"title" json:"title"`
	Synopsis     string             `bson:"synopsis,omitempty" json:"synopsis,omitempty"`
	Studio       string             `bson:"studio,omitempty" json:"studio,omitempty"`
	Image        string             `bson:"image,omitempty" json:"image,omitempty"`
	TrailerURL   string             `bson:"trailer_url,omitempty" json:"trailer_url,omitempty"`
	ReleaseDates []time.Time        `bson:"release_dates,omitempty" json:"release_dates,omitempty"`
	Tags         []string           `bson:"tags,omitempty"   json:"tags,omitempty"`
	Featured     bool               `bson:"featured,omitempty" json:"featured,omitempty"`
	CreatedAt    time.Time          `bson:"created_at,omitempty" json:"created_at,omitempty"`
	UpdatedAt    *time.Time         `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Invite struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Token     string             `bson:"token" json:"token"`
	Role      string             `bson:"role" json:"role"`
	InviteEligible bool              `bson:"inviteEligible" json:"inviteEligible"`
	CreatedBy string             `bson:"createdBy" json:"createdBy"`
	Used      bool               `bson:"used" json:"used"`
	UsedAt    *time.Time         `bson:"usedAt,omitempty" json:"usedAt,omitempty"`
	ExpiresAt time.Time          `bson:"expiresAt" json:"expiresAt"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}

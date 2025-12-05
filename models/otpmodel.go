package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OTP struct {
	ID        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Email            string     `json:"email" bson:"email"`
	EmailOTPHash      string     `bson:"emailOTPHash,omitempty" json:"-"`
	EmailOTPExpiresAt *time.Time `bson:"emailOTPExpiresAt,omitempty" json:"emailOTPExpiresAt,omitempty"`
	EmailOTPAttempts  int        `bson:"emailOTPAttempts,omitempty" json:"emailOTPAttempts,omitempty"`
}
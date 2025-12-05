package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)




type User struct {
    ID        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
    Username  string             `json:"username" bson:"username"`
    Email     string             `json:"email" bson:"email"`
    Phone     string             `json:"phone" bson:"phone"`
    Password  string             `json:"password,omitempty" bson:"password,omitempty"`
    InviteEligible bool          `bson:"inviteeligible" json:"inviteeligible"`
    Role      string             `json:"role" bson:"role"`
    Provider  string             `json:"provider" bson:"provider"` // "local" or "google"
    JoinedAt  time.Time          `json:"joinedAt" bson:"joinedAt"`
    IsActive  bool               `json:"isactive" bson:"isactive"`
    BlockedUsers []primitive.ObjectID `bson:"blocked_users,omitempty" json:"blocked_users,omitempty"`

    EmailOTPHash      string     `bson:"emailOTPHash,omitempty" json:"-"`
    EmailOTPExpiresAt *time.Time `bson:"emailOTPExpiresAt,omitempty" json:"emailOTPExpiresAt,omitempty"`
    EmailOTPAttempts  int        `bson:"emailOTPAttempts,omitempty" json:"emailOTPAttempts,omitempty"`

    // ✅ Add this
    Avatar string `json:"avatar" bson:"avatar"`
	
    Plan        string      `bson:"plan,omitempty" json:"plan,omitempty"`
PlanExpiry  *time.Time  `bson:"plan_expiry,omitempty" json:"plan_expiry,omitempty"`
IsPro       bool        `bson:"is_pro" json:"is_pro"`
ProExpires  *time.Time  `bson:"pro_expires,omitempty" json:"pro_expires,omitempty"`




}























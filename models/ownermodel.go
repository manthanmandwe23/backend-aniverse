package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Owner stores a single "owner" record used for owner-secret recovery and rotation.
// This unified model includes both the older "generic OTP" fields and explicit
// Email/Phone OTP fields so existing controller variants compile without edits.
type Owner struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Username  string             `json:"username"`
	Password  string             `json:"password"`
	Email     string             `bson:"email" json:"email"`
	Phone     string             `bson:"phone" json:"phone"`
	Role      string             `bson:"role"  json:"role"`
	InviteEligible bool          `bson:"inviteeligible" json:"inviteeligible"`
	HashedKey string             `bson:"hashedKey" json:"-"`

	// Recovery contacts and verified flags
	RecoveryEmail         string `bson:"recoveryEmail,omitempty" json:"recoveryEmail,omitempty"`
	RecoveryPhone         string `bson:"recoveryPhone,omitempty" json:"recoveryPhone,omitempty"`
	RecoveryEmailVerified bool   `bson:"recoveryEmailVerified,omitempty" json:"recoveryEmailVerified,omitempty"`
	RecoveryPhoneVerified bool   `bson:"recoveryPhoneVerified,omitempty" json:"recoveryPhoneVerified,omitempty"`

	// === Generic OTP fields (older controllers may use these) ===
	OTPHash      string     `bson:"otpHash,omitempty" json:"-"`
	OTPExpiresAt *time.Time `bson:"otpExpiresAt,omitempty" json:"otpExpiresAt,omitempty"`
	OTPAttempts  int        `bson:"otpAttempts,omitempty" json:"otpAttempts,omitempty"`

	// === Explicit Email / Phone OTP fields (newer controllers may use these) ===
	EmailOTPHash      string     `bson:"emailOTPHash,omitempty" json:"-"`
	EmailOTPExpiresAt *time.Time `bson:"emailOTPExpiresAt,omitempty" json:"emailOTPExpiresAt,omitempty"`
	EmailOTPAttempts  int        `bson:"emailOTPAttempts,omitempty" json:"emailOTPAttempts,omitempty"`

	PhoneOTPHash      string     `bson:"phoneOTPHash,omitempty" json:"-"`
	PhoneOTPExpiresAt *time.Time `bson:"phoneOTPExpiresAt,omitempty" json:"phoneOTPExpiresAt,omitempty"`
	PhoneOTPAttempts  int        `bson:"phoneOTPAttempts,omitempty" json:"phoneOTPAttempts,omitempty"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
}

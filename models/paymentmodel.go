package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Razorpay payment record
type Payment struct {
	ID                 primitive.ObjectID  `bson:"_id,omitempty" json:"id,omitempty"`
	RazorpayOrderID    string              `bson:"razorpay_order_id,omitempty" json:"razorpay_order_id,omitempty"`
	RazorpayPaymentID  string              `bson:"razorpay_payment_id,omitempty" json:"razorpay_payment_id,omitempty"`
	RazorpaySignature  string              `bson:"razorpay_signature,omitempty" json:"razorpay_signature,omitempty"`
	Amount             int64               `bson:"amount" json:"amount"`     // paisa (INR smallest unit)
	Currency           string              `bson:"currency" json:"currency"` // "INR"
	Status             string              `bson:"status" json:"status"`
	CreatorID          *primitive.ObjectID `bson:"creator_id,omitempty" json:"creator_id,omitempty"`
	CreatedAt          time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt          *time.Time          `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}

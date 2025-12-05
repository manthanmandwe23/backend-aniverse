// In your config/db.go, you declared:
// var Client *mongo.Client
// *mongo.Client = a pointer to the MongoDB client object provided by the official Mongo driver.
//
// That object represents a connection pool to your MongoDB server (local or Atlas).
//
// So yes, you’re right ✅:
// 👉 config.Client tells Go how to talk to MongoDB (where it’s running, credentials, etc.).
//
// 🔹 config.Client == nil
//
// At the start of your program, Client has no value → it’s nil.
// After you call config.InitClient(), it connects and assigns Client = client.
//
// So the check:
// if config.Client == nil {
// return fmt.Errorf("InitCollections: Mongo client is nil (did you call config.InitClient first?)")
// }
// means:
// 👉 “If we try to use collections but haven’t connected to MongoDB yet, stop and give an error instead of crashing.”
package controllers

import (
	"context"
	"fmt"
	"log"
	"os"

	"animecommunityproject/config"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	Anime *mongo.Collection
	Post  *mongo.Collection
	Vote  *mongo.Collection
	User  *mongo.Collection
	Invite *mongo.Collection
	Owner *mongo.Collection
	Block *mongo.Collection
	Comment *mongo.Collection
    Like    *mongo.Collection
	Poll     *mongo.Collection
	Community  *mongo.Collection
	Otp *mongo.Collection


	// Comment *mongo.Collection
	Notification *mongo.Collection
	Report  *mongo.Collection
	ChatRoom    *mongo.Collection
    ChatMessage *mongo.Collection
	 Payment *mongo.Collection
	 Slider *mongo.Collection
	 Messages *mongo.Collection
	

)

// InitCollections initializes all MongoDB collections.
// Must be called AFTER config.InitClient().
func InitCollections() error {
	if config.Client == nil {
		return fmt.Errorf("InitCollections: Mongo client is nil (did you call config.InitClient first?)")
	}

	// ensure unique index on razorpay_order_id
if Payment != nil {
    idxModel := mongo.IndexModel{
        Keys: bson.D{{Key: "razorpay_order_id", Value: 1}},
        Options: options.Index().SetUnique(true).SetBackground(true),
    }
    if _, err := Payment.Indexes().CreateOne(context.Background(), idxModel); err != nil {
        log.Println("warning: create index on payments:", err)
    }
}


	// Read DB name from env, fallback to default
	dbName := os.Getenv("MONGO_DB_NAME")
	if dbName == "" {
		dbName = "Animeverse"
	}

	db := config.Client.Database(dbName)
	Anime = db.Collection("Anime")
	
	Vote  = db.Collection("Vote")
	User  = db.Collection("User")
	Invite  = db.Collection("Invite")
	Owner = db.Collection("Owner")
	Post = db.Collection("Post")
	Block = db.Collection("Block")
	Comment = db.Collection("Comment")
    Like    = db.Collection("Like")
	Poll   = db.Collection("Poll")
	Community = db.Collection("Community")

	// Comment = db.Collection("Comment")
	Notification = db.Collection("Notification")
	Report=db.Collection("Report")
	ChatRoom = db.Collection("ChatRoom")
    ChatMessage = db.Collection("ChatMessage")
	Payment = db.Collection("Payment")
	Otp= db.Collection("Otp")

    Slider = db.Collection("Slider")
	// after other collections
Messages = db.Collection("messages")

	



	fmt.Println("✅ Collections initialized for DB:", dbName)
	return nil
}

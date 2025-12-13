package controllers

import (
	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CreateNotification — used internally by other controllers (async-safe)
// his defines a function named CreateNotification which is meant to create and save a notification in the database.
// userID → The user who will receive the notification.
// senderID → The user who triggered/sent the notification.
// notifType → The type of notification (e.g., "like", "comment", "invite").
// message → The content/text of the notification.
// channel → The delivery channel, like "email", "app", etc.
// entityID → A reference (pointer) to some related object (like a post ID, comment ID, etc.).
// It’s a pointer because it’s optional — can be nil if not needed.
// Why use a goroutine here?
// // Because creating and inserting a notification into the database is not an urgent operation for the main request.
// We can safely perform it in the background, without making the user wait.
// For example:
// User likes a post → notification can be saved in background while response is sent immediately.
// This improves performance and responsiveness.
// entityID is optional (that’s why it’s a pointer *primitive.ObjectID).
// It is used to link the notification to a specific entity in your system.
// Post	Notification: “Someone liked your post” → link to that post’s ID
// Comment	Notification: “Someone replied to your comment” → link to comment ID
// User	Notification: “You got a new friend request” → link to requesting user ID
// 
// THIS IS EXPLANATION FOR AFTER WE APPLIED WaitGroup:=
// so basically we pass id as parameter so that each goroutien should handle different user not same user  means goroutien A should handle userA , and goroutien B should handle userB, without passing id 2 differnt goroutien might work on same user am i right

func CreateNotification(userID, senderID primitive.ObjectID, notifType, message, channel string, entityID *primitive.ObjectID) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		notification := models.Notification{
			UserID:    userID,
			SenderID:  &senderID,
			Type:      notifType,
			Message:   message,
			Channel:   channel,
			IsRead:    false,
			CreatedAt: time.Now(),
		}
		if entityID != nil {
			notification.EntityID = entityID
		}

		_, err := Notification.InsertOne(ctx, notification)
		if err != nil {
			log.Printf("⚠️ Failed to create notification: %v\n", err)
		}
	}()
}

// Get all notifications for logged-in user
func GetMyNotifications(w http.ResponseWriter, r *http.Request) {
	userHex := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userHex)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cur, err := Notification.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch notifications")
		return
	}
	defer cur.Close(ctx)

	var notifs []models.Notification
	if err := cur.All(ctx, &notifs); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "decode error")
		return
	}

	utils.SendSuccess(w, "ok", notifs)
}

// Mark notification as read
func MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid id")
		return
	}

	userHex := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userHex)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	_, err = Notification.UpdateOne(ctx,
		bson.M{"_id": objID, "user_id": userID},
		bson.M{"$set": bson.M{"is_read": true}},
	)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "update failed")
		return
	}
	utils.SendSuccess(w, "marked as read", nil)
}

// Delete notification
func DeleteNotification(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid id")
		return
	}

	userHex := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userHex)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	_, err = Notification.DeleteOne(ctx, bson.M{"_id": objID, "user_id": userID})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "delete failed")
		return
	}
	utils.SendSuccess(w, "deleted", nil)
}

// Admin route — broadcast system notification
func BroadcastSystemNotification(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Message string `json:"message"`
		Channel string `json:"channel"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid payload")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	cur, _ := User.Find(ctx, bson.M{})
	defer cur.Close(ctx)
	var users []models.User
	_ = cur.All(ctx, &users)

	var wg sync.WaitGroup
	for _, user := range users {
		wg.Add(1)
		go func(u models.User) {
			defer wg.Done()
			CreateNotification(u.ID, primitive.NilObjectID, "system", payload.Message, payload.Channel, nil)
		}(user)
	}
	wg.Wait()

	utils.SendSuccess(w, "system notification broadcasted", nil)
}

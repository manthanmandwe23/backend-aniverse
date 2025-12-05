package controllers

import (
	"context"
	"net/http"
	"time"

	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Ensure Block collection exists in InitCollections(): Block = db.Collection("Block")

// POST /api/users/{id}/block
func BlockUser(w http.ResponseWriter, r *http.Request) {
	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	blockerHex := uidCtx.(string)

	targetHex := mux.Vars(r)["_id"]
	if targetHex == "" {
		utils.SendErr(w, http.StatusBadRequest, "target user id required")
		return
	}

	blockerOID, err := primitive.ObjectIDFromHex(blockerHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid auth user id")
		return
	}
	targetOID, err := primitive.ObjectIDFromHex(targetHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid target user id")
		return
	}
	if blockerOID == targetOID {
		utils.SendErr(w, http.StatusBadRequest, "you cannot block yourself")
		return
	}

	// verify target user exists (optional but nice)
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	var dummy models.User
	if err := User.FindOne(ctx, bson.M{"_id": targetOID, "isactive": true}).Decode(&dummy); err != nil {
		utils.SendErr(w, http.StatusNotFound, "target user not found")
		return
	}

	// unique index (created once)
	_ = ensureBlockUniqueIndex(ctx)

	// idempotent upsert: try insert; if duplicate -> treat as success
	doc := models.Block{
		ID:        primitive.NewObjectID(),
		Blocker:   blockerOID,
		Blocked:   targetOID,
		CreatedAt: time.Now().UTC(),
	}

	_, err = Block.InsertOne(ctx, doc)
	if err != nil {
		// duplicate = already blocked
		// err here is the error returned from Block.InsertOne(ctx, doc).
        // // If the error is of type mongo.WriteException, that means MongoDB is telling you something went wrong during a write operation (insert, update, delete).
        // A WriteException contains a slice called WriteErrors []WriteError.
        //Each WriteError has a Code and Message.

		// Code 11000 = duplicate key error (you tried to insert a document with a field that must be unique, but already exists).
        // So:
        // we.WriteErrors = list of all write errors MongoDB gave you.
        // len(we.WriteErrors) > 0 = make sure there is at least one error.
        // we.WriteErrors[0].Code == 11000 = specifically check if it’s a duplicate key error.
        // // 👉 This is how your code tells the difference between “already blocked” vs “something else went wrong.”
		we, ok := err.(mongo.WriteException); 
		if ok && len(we.WriteErrors) > 0 && we.WriteErrors[0].Code == 11000 {
			utils.SendSuccess(w, "already blocked", nil)
			return
		}
		utils.SendErr(w, http.StatusInternalServerError, "failed to block user")
		return
	}

	utils.SendSuccess(w, "user blocked", nil)
}

// POST /api/users/{id}/unblock
func UnblockUser(w http.ResponseWriter, r *http.Request) {
	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	blockerHex := uidCtx.(string)

	targetHex := mux.Vars(r)["_id"]
	if targetHex == "" {
		utils.SendErr(w, http.StatusBadRequest, "target user id required")
		return
	}

	blockerOID, err := primitive.ObjectIDFromHex(blockerHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid auth user id")
		return
	}
	targetOID, err := primitive.ObjectIDFromHex(targetHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid target user id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	_, err = Block.DeleteOne(ctx, bson.M{"blocker": blockerOID, "blocked": targetOID})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to unblock user")
		return
	}

	// idempotent: even if nothing was deleted, return success
	utils.SendSuccess(w, "user unblocked", nil)
}

// GET /api/users/me/blocks  -> list of users I have blocked (with basic profile info)

func ListMyBlockedUsers(w http.ResponseWriter, r *http.Request) {
	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	blockerHex := uidCtx.(string)
	blockerOID, err := primitive.ObjectIDFromHex(blockerHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid auth user id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
    
	// fetch all block rows at once
	//fetch all the documents with blocker = blockerOID and store then all in slice of he documents with b
    //[]models.Block using cur.All then loop through all the document and look for blocked user ids       b.Blocked and append that all blocked user id in slice of []primitive.ObjectID if no blocked users found len(blockedIDs) == 0 return empty interface
	var blocks []models.Block
	cur, err := Block.Find(ctx, bson.M{"blocker": blockerOID})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch blocks")
		return
	}
	if err := cur.All(ctx, &blocks); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to decode blocks")
		return
	}

	// extract blocked user IDs
	blockedIDs := make([]primitive.ObjectID, 0, len(blocks))
	for _, b := range blocks {
		blockedIDs = append(blockedIDs, b.Blocked)
	}

	if len(blockedIDs) == 0 {
		utils.SendSuccess(w, "ok", []interface{}{})
		return
	}

	// fetch user profiles in one go
	// “Find users whose _id is inside the list blockedIDs.” "$in"=inside
	// projection controls which fields MongoDB should return.
	// Why this is useful?
    // Security → don’t leak sensitive fields (like passwordHash).
	// 1 means include this field in the result.
    // 0 means exclude this field from the result.
	// here MongoDB include "_id" automatically therefore we done "_id":0,
	var users []bson.M
	userCur, err := User.Find(
		ctx,
		bson.M{"_id": bson.M{"$in": blockedIDs}},
		options.Find().SetProjection(bson.M{
			"username": 1,
			"email":    1,
			"provider": 1,
			"_id":0,
		}),
	)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to load user profiles")
		return
	}
	if err := userCur.All(ctx, &users); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to decode user profiles")
		return
	}

	utils.SendSuccess(w, "ok", users)
}

// create unique index: blocker + blocked
// Imagine your app without any index:
// Alice blocks Bob → ✅ record saved in DB.
// Alice blocks Bob again (accidentally clicks twice) → ❌ another duplicate record is saved.
// Now DB has two “Alice blocked Bob” rows.
// When you check “who did Alice block?”, Bob shows up twice. Messy, right?
// You don’t want that. You want only one record per blocker–blocked pair.

// “For every document in the blocks collection, the pair (blocker, blocked) must always be unique.”

// Block is your MongoDB collection for block records.
// Block.Indexes() gives access to index management functions for that collection.
// CreateOne creates a new index in MongoDB.

// "blocker" → the user who blocks someone.
// "blocked" → the user being blocked.
// Value: 1 means ascending order index (direction doesn’t matter much here).
// Together, this is a compound index → MongoDB ensures uniqueness on the combination of (blocker, blocked)
// 
// SetUnique(true) → MongoDB will enforce that the (blocker, blocked) pair must be unique.
//SetName("uniq_block_pair") → you give a friendly name to the index in Mongo (makes debugging easier)..

//Returns nil if the index was created successfully.
//Returns an error if index creation failed (e.g., permissions issue).

func ensureBlockUniqueIndex(ctx context.Context) error {
	_, err := Block.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "blocker", Value: 1},
			{Key: "blocked", Value: 1},
		},
		Options: options.Index().SetUnique(true).SetName("uniq_block_pair"),
	})
	return err
}

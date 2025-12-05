package controllers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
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


// Collections needed (add to InitCollections): Comment, Like
// ------------------------- COMMENTS -------------------------

// POST /api/posts/{id}/comments
// Body: { "body":"...", "parentId":"<optional comment id>" }
func CreateComment(w http.ResponseWriter, r *http.Request) {
	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userHex := uidCtx.(string)
	userOID, err := primitive.ObjectIDFromHex(userHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid user id")
		return
	}

	postId := mux.Vars(r)["id"]
	postOID, err := primitive.ObjectIDFromHex(postId)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		return
	}

	// fetch post (check active, lock, and blocked)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var post models.Post
	if err := Post.FindOne(ctx, bson.M{"_id": postOID, "is_active": true}).Decode(&post); err != nil {
		utils.SendErr(w, http.StatusNotFound, "post not found")
		return
	}

	// block check: if either side blocked, deny
	blocked, _ := isBlockedBetween(ctx, userOID, post.AuthorID)
	if blocked {
		utils.SendErr(w, http.StatusForbidden, "you cannot interact with this author")
		return
	}

	// lock check
	if post.IsLocked {
		utils.SendErr(w, http.StatusForbidden, "comments are locked on this post")
		return
	}

	// parse body
	var req struct {
		Body     string `json:"body"`
		ParentID string `json:"parentId,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		utils.SendErr(w, http.StatusBadRequest, "comment body required")
		return
	}
    
	// so here We create a variable that might store the ID of the parent comment.It’s a pointer because sometimes there’s no parent (for top-level comments). 
	// // means their are 2 type of comment is going on here the main comment (top-level comments) on that particular post and someone is commenting by replying to someone else's comment
	// for exp:
	// Someone comments: “Nice post!” ✅ (normal comment)
    // Another person replies: “Yeah, I agree!” ✅ (reply to that comment)
	// so we need to check if comment user is sending is main comment or reply to someone else's comment their for we declared a variable here parentOID of type *primitive.ObjectID if req.ParentID is empty or nil means user has not send parentid means it is main comment and if req.ParentID!="" means user sent parentId means it is the id of that user whome the user is replying
	// MongoDB uses special IDs called ObjectID, not plain strings.So we convert the parentId string into an actual ObjectID (pid).If conversion works fine → we save it inside parentOID.
	// main thing to remember here parentId is not the id of user whose comment another user is replying, it is the id of that particular comment user is replying, because whenever user comments(main comment) it get store in comment collection with unique primitive.objectid
	var parentOID *primitive.ObjectID
	if req.ParentID != "" {
		pid, err := primitive.ObjectIDFromHex(req.ParentID); 
		if err == nil {
			parentOID = &pid
			// (optional) verify parent comment belongs to same post
			var parent models.Comment
			if err := Comment.FindOne(ctx, bson.M{"_id": pid, "post_id": postOID, "is_active": true}).Decode(&parent); err != nil {
				utils.SendErr(w, http.StatusBadRequest, "invalid parent comment")
				return
			}
		} else {
			utils.SendErr(w, http.StatusBadRequest, "invalid parentId")
			return
		}
	}

	comment := models.Comment{
		ID:        primitive.NewObjectID(),
		PostID:    postOID,
		AuthorID:  userOID,
		Body:      body,
		ParentID:  parentOID,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
	}

	if _, err := Comment.InsertOne(ctx, comment); err != nil {
		log.Println("CreateComment insert error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	// increment comment_count on post
	if _, err := Post.UpdateOne(ctx, bson.M{"_id": postOID}, bson.M{"$inc": bson.M{"comment_count": 1}}); err != nil {
		log.Println("CreateComment counter error:", err)
	}

	// (later) notifications to post author / mentioned users

	utils.SendSuccess(w, "comment added", comment)
}

// GET /api/posts/{id}/comments?parent=<id optional>&page=1&limit=20&sort=created_at&order=asc|desc
func ListComments(w http.ResponseWriter, r *http.Request) {
	postId := mux.Vars(r)["id"]
	postOID, err := primitive.ObjectIDFromHex(postId)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		return
	}

	// pagination + sorting
	page := 1
	limit := 20
	p, err := strconvAtoiSafe(r.URL.Query().Get("page")); 
	if p > 0 && err == nil {
		page = p
	}
	l, err := strconvAtoiSafe(r.URL.Query().Get("limit")); 
	if l > 0 && l <= 100 && err == nil {
		limit = l
	}
	sortField := r.URL.Query().Get("sort")
	if sortField == "" {
		sortField = "created_at"
	}
	order := -1
	if strings.ToLower(r.URL.Query().Get("order")) == "asc" {
		order = 1
	}
    

	var parentFilter bson.M
	pid := strings.TrimSpace(r.URL.Query().Get("parent")); 
	if pid != "" {
		parentOID, err := primitive.ObjectIDFromHex(pid); 
		if err == nil {
			parentFilter = bson.M{"parent_id": parentOID}
		} else {
			utils.SendErr(w, http.StatusBadRequest, "invalid parent")
			return
		}
	} else {
		parentFilter = bson.M{"parent_id": bson.M{"$exists": false}}
	}

	filter := bson.M{
		"post_id":   postOID,
		"is_active": true,
	}
	for k, v := range parentFilter {
		filter[k] = v
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	opts := options.Find().
		SetSort(bson.D{{Key: sortField, Value: order}}).
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit))

	cur, err := Comment.Find(ctx, filter, opts)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch comments")
		return
	}
	defer cur.Close(ctx)

	var items []models.Comment
	if err := cur.All(ctx, &items); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to decode comments")
		return
	}

	total, _ := Comment.CountDocuments(ctx, filter)

	utils.SendSuccess(w, "ok", map[string]interface{}{
		"items": items,
		"page":  page,
		"limit": limit,
		"total": total,
		"pages": int((total + int64(limit) - 1) / int64(limit)),
	})
}

// PATCH /api/comments/{id}  (author or admin)
func UpdateComment(w http.ResponseWriter, r *http.Request) {
	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userHex := uidCtx.(string)
	userOID, _ := primitive.ObjectIDFromHex(userHex)

	cid := mux.Vars(r)["id"]
	cOID, err := primitive.ObjectIDFromHex(cid)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid comment id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var c models.Comment
	if err := Comment.FindOne(ctx, bson.M{"_id": cOID, "is_active": true}).Decode(&c); err != nil {
		utils.SendErr(w, http.StatusNotFound, "comment not found")
		return
	}

	// author or admin
	roleCtx := r.Context().Value(middleware.RoleKey)
	isAdmin := roleCtx != nil && roleCtx.(string) == "admin"
	if c.AuthorID != userOID && !isAdmin {
		utils.SendErr(w, http.StatusForbidden, "not allowed")
		return
	}

	var req struct{ Body string `json:"body"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	newBody := strings.TrimSpace(req.Body)
	if newBody == "" {
		utils.SendErr(w, http.StatusBadRequest, "comment body required")
		return
	}

	now := time.Now().UTC()
	_, err = Comment.UpdateOne(ctx, bson.M{"_id": cOID}, bson.M{
		"$set": bson.M{"body": newBody, "edited": true, "updated_at": now},
	})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to update")
		return
	}

	utils.SendSuccess(w, "comment updated", nil)
}

// DELETE /api/comments/{id} (soft delete) — author or admin
func DeleteComment(w http.ResponseWriter, r *http.Request) {
	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userHex := uidCtx.(string)
	userOID, _ := primitive.ObjectIDFromHex(userHex)

	cid := mux.Vars(r)["id"]
	cOID, err := primitive.ObjectIDFromHex(cid)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid comment id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var c models.Comment
	if err := Comment.FindOne(ctx, bson.M{"_id": cOID}).Decode(&c); err != nil {
		utils.SendErr(w, http.StatusNotFound, "comment not found")
		return
	}

	// author or admin
	roleCtx := r.Context().Value(middleware.RoleKey)
	isAdmin := roleCtx != nil && roleCtx.(string) == "admin"
	if c.AuthorID != userOID && !isAdmin {
		utils.SendErr(w, http.StatusForbidden, "not allowed")
		return
	}

	// soft delete
	if _, err := Comment.UpdateOne(ctx, bson.M{"_id": cOID}, bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now().UTC()}}); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to delete")
		return
	}

	// decrement post comment_count
	if _, err := Post.UpdateOne(ctx, bson.M{"_id": c.PostID}, bson.M{"$inc": bson.M{"comment_count": -1}}); err != nil {
		log.Println("DeleteComment counter error:", err)
	}

	utils.SendSuccess(w, "comment deleted", nil)
}

// ------------------------- LIKES -------------------------

// POST /api/posts/{id}/like  (toggle)
func ToggleLikePost(w http.ResponseWriter, r *http.Request) {
	toggleLikeTarget(w, r, "post")
}

// POST /api/comments/{id}/like  (toggle)
func ToggleLikeComment(w http.ResponseWriter, r *http.Request) {
	toggleLikeTarget(w, r, "comment")
}

func toggleLikeTarget(w http.ResponseWriter, r *http.Request, target string) {
	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userHex := uidCtx.(string)
	userOID, err := primitive.ObjectIDFromHex(userHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid user id")
		return
	}

	id := mux.Vars(r)["id"]
	targetOID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Fetch post/comment to check existence, active, and block relation
	switch target {
	case "post":
		var p models.Post
		err := Post.FindOne(ctx, bson.M{"_id": targetOID, "is_active": true}).Decode(&p); 
		if err != nil {
			utils.SendErr(w, http.StatusNotFound, "post not found")
			return
		}
		// block check
		if blocked, _ := isBlockedBetween(ctx, userOID, p.AuthorID); blocked {
			utils.SendErr(w, http.StatusForbidden, "you cannot interact with this author")
			return
		}
	case "comment":
		var c models.Comment
		err := Comment.FindOne(ctx, bson.M{"_id": targetOID, "is_active": true}).Decode(&c); 
		if err != nil {
			utils.SendErr(w, http.StatusNotFound, "comment not found")
			return
		}
		// fetch comment's post to get author
		var p models.Post
		if err := Post.FindOne(ctx, bson.M{"_id": c.PostID}).Decode(&p); err == nil {
			if blocked, _ := isBlockedBetween(ctx, userOID, p.AuthorID); blocked {
				utils.SendErr(w, http.StatusForbidden, "you cannot interact with this author")
				return
			}
		}
	default:
		utils.SendErr(w, http.StatusBadRequest, "invalid target")
		return
	}

	// unique toggle: like exists? remove it; else add it
	unique := bson.M{"target": target, "target_id": targetOID, "user_id": userOID}

	var existing models.Like
	err = Like.FindOne(ctx, unique).Decode(&existing)
	if err == mongo.ErrNoDocuments {
		// add like
		_ = ensureLikeUniqueIndex(ctx) // create once
		_, err := Like.InsertOne(ctx, models.Like{
			ID:        primitive.NewObjectID(),
			Target:    target,
			TargetID:  targetOID,
			UserID:    userOID,
			CreatedAt: time.Now().UTC(),
		})
		if err != nil {
			log.Println("ToggleLike insert error:", err)
			utils.SendErr(w, http.StatusInternalServerError, "failed to like")
			return
		}
		// inc counter
		incLikeCount(ctx, target, targetOID, +1)
		utils.SendSuccess(w, "liked", map[string]interface{}{"liked": true})
		return
	} else if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to toggle like")
		return
	}

	// remove like
	if _, err := Like.DeleteOne(ctx, unique); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to unlike")
		return
	}
	incLikeCount(ctx, target, targetOID, -1)
	utils.SendSuccess(w, "unliked", map[string]interface{}{"liked": false})
}
// It’s creating a unique index in MongoDB for the Like collection.
// This ensures that a user can like a specific thing (post/comment/etc.) only once.
// this line "Like.Indexes().CreateOne(ctx, mongo.IndexModel{" says : Hey MongoDB, in the Like collection, I want to create a new index.”
// These are the fields we’re indexing on:
// "target" → what kind of thing is being liked (e.g., "post" or "comment").
// "target_id" → the specific post or comment ID.
// "user_id" → who liked it.
// Setting Value: 1 means ascending order — it’s just how indexes are defined.
// So together, this makes one composite index based on these three fields.
// .SetUnique(true) → means MongoDB will not allow two documents with the same combination of
// (target, target_id, user_id).
// ✅ So one user can’t like the same post twice.
// If they try, MongoDB will throw a duplicate key error.
// // .SetName("uniq_like_target_user") → gives a readable name to the index (for debugging or viewing in MongoDB Compass).
// return err
// If the index creation fails (for example, MongoDB issue), it returns the error.
// Otherwise, returns nil.
// 
func ensureLikeUniqueIndex(ctx context.Context) error {
	_, err := Like.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "target", Value: 1},
			{Key: "target_id", Value: 1},
			{Key: "user_id", Value: 1},
		},
		Options: options.Index().SetUnique(true).SetName("uniq_like_target_user"),
	})
	return err
}

// ctx: context for MongoDB operations (used to cancel/timeout safely).
// target: tells what is being liked — "post" or "comment".
// id: the _id of that post or comment.
// delta: how much to change the count by.
// +1 → for adding a like ❤️
// -1 → for removing a like 💔
func incLikeCount(ctx context.Context, target string, id primitive.ObjectID, delta int) {
	switch target {
	case "post":
		_, err := Post.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$inc": bson.M{"like_count": delta}})
		if err != nil {
			log.Println("incLikeCount post error:", err)
		}
	case "comment":
		_, err := Comment.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$inc": bson.M{"like_count": delta}})
		if err != nil {
			log.Println("incLikeCount comment error:", err)
		}
	}
}

// small helper
func strconvAtoiSafe(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	return strconv.Atoi(s)
}

// controllers/posts.go
package controllers

import (
	// "bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	// "fmt"
	// "io"
	"log"
	// "mime/multipart"
	"net/http"
	// "os"
	// "path/filepath"
	// "strconv"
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

// NOTE: Ensure controllers.InitCollections sets "Post" and "Block" collections (see instructions below).

// CreatePost - POST /api/posts
// Body: { title, body, media: [{url,type}], scope, scopeId, tags:[], mentionedUsers: [hexIds], taggedCreators: [hexIds], isNSFW:false }

// func CreatePost(w http.ResponseWriter, r *http.Request) {
// Auth required
// userHex := r.Context().Value(middleware.UserIDKey)
// if userHex == nil {
// utils.SendErr(w, http.StatusUnauthorized, "authentication required")
// return
// }
// userID, err := primitive.ObjectIDFromHex(userHex.(string))
// if err != nil {
// utils.SendErr(w, http.StatusBadRequest, "invalid auth context")
// return
// }
//
// Parse payload
//
//
// var payload struct {
// Title  string         `json:"title"`
// Body   string         `json:"body"`
// Media  []models.Media `json:"media"` // 👈 FIXED TYPE
// Tags   []string       `json:"tags"`
// Scope  string         `json:"scope"`
// ScopeID string        `json:"scopeId"`
// }
//
// if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
// utils.SendErr(w, http.StatusBadRequest, "invalid request body")
// return
// }
//
// Normalize scope
// scope := "global"
// if payload.Scope != "" {
// scope = payload.Scope
// }
//
// var scopeOID *primitive.ObjectID
// if payload.ScopeID != "" {
// oid, err := primitive.ObjectIDFromHex(payload.ScopeID)
// if err != nil {
// utils.SendErr(w, http.StatusBadRequest, "invalid scopeId")
// return
// }
// scopeOID = &oid
// }
//
// Validate community if needed
// if scope == "community" {
// if scopeOID == nil {
// utils.SendErr(w, http.StatusBadRequest, "community id required for community posts")
// return
// }
// load community and check membership/privacy
// ctxChk, cancelChk := context.WithTimeout(context.Background(), 10*time.Second)
// defer cancelChk()
//
// var comm models.Community
// if err := Community.FindOne(ctxChk, bson.M{"_id": *scopeOID}).Decode(&comm); err != nil {
// utils.SendErr(w, http.StatusNotFound, "community not found")
// return
// }
// if private community, ensure user is a member
// if comm.IsPrivate {
// ok, err := IsUserMemberOfCommunity(ctxChk, userID, *scopeOID)
// if err != nil {
// utils.SendErr(w, http.StatusInternalServerError, "failed to validate membership")
// return
// }
// if !ok {
// utils.SendErr(w, http.StatusForbidden, "you must join the community to post")
// return
// }
// }
// }
//
// Build post document
// post := models.Post{
// ID:        primitive.NewObjectID(),
// AuthorID:  userID,
// Title:     payload.Title,
// Body:      payload.Body,
// Media: payload.Media,
// Tags:      payload.Tags,
// Scope:     models.PostScope(payload.Scope),
// IsActive:  true,
// CreatedAt: time.Now(),
// }
// if scopeOID != nil {
// post.ScopeID = scopeOID
// }
//
// Insert post
// ctx, cancel := context.WithTimeout(r.Context(), 10 * time.Second)
// defer cancel()
//
// if _, err := Post.InsertOne(ctx, post); err != nil {
// utils.SendErr(w, http.StatusInternalServerError, "failed to create post")
// return
// }
//
// Async notification: notify community creator (if community post)
// if scope == "community" && scopeOID != nil {
// go func(commID primitive.ObjectID, author primitive.ObjectID, postID primitive.ObjectID) {
// short context for notification
// nctx, ncancel := context.WithTimeout(context.Background(), 5*time.Second)
// defer ncancel()
//
// var comm models.Community
// if err := Community.FindOne(nctx, bson.M{"_id": commID}).Decode(&comm); err == nil {
// sender is author; send in-app notification to community creator
// // CreateNotification(comm.CreatedBy, author, "post", "New post in your community", "in-app", &postID)
// }
// no else: notification failure is non-critical
// }(*scopeOID, userID, post.ID)
// }
//
// Response
// utils.SendSuccess(w, "post created", post)
// }

// CreatePost - POST /api/posts (Cloud + JSON)


func CreatePost(w http.ResponseWriter, r *http.Request) {
	uid := r.Context().Value(middleware.UserIDKey)
	if uid == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userID, _ := primitive.ObjectIDFromHex(uid.(string))

	var body string
	var tags []string
	var media []models.Media

	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {

		if err := r.ParseMultipartForm(50 << 20); err != nil {
			utils.SendErr(w, http.StatusBadRequest, "invalid form data")
			return
		}

		body = strings.TrimSpace(r.FormValue("body"))

		// Parse tags
		var inTags []string
		_ = json.Unmarshal([]byte(r.FormValue("tags")), &inTags)
		for _, t := range inTags {
			t = strings.ToLower(strings.TrimSpace(t))
			if t != "" {
				tags = append(tags, t)
			}
		}

		files := r.MultipartForm.File["images"]

		for _, hdr := range files {
			f, err := hdr.Open()
			if err != nil {
				continue
			}

			ext := filepath.Ext(hdr.Filename)
			name := primitive.NewObjectID().Hex() + ext

			// Save temporarily in OS temp folder
			tempPath := filepath.Join(os.TempDir(), name)
			dst, err := os.Create(tempPath)
			if err != nil {
				f.Close()
				continue
			}

			_, err = io.Copy(dst, f)
			f.Close()
			dst.Close()

			if err != nil {
				continue
			}

			// Upload to Cloudinary
			cloudURL, err := utils.UploadToCloudinary(tempPath)
			if err != nil {
				log.Println("cloudinary upload error:", err)
				continue
			}

			media = append(media, models.Media{
				URL:  cloudURL,
				Type: "image",
			})
		}

	} else {
		// JSON upload (no files)
		var p struct {
			Title string         `json:"title"`
			Body  string         `json:"body"`
			Tags  []string       `json:"tags"`
			Media []models.Media `json:"media"`
			Scope string         `json:"scope"`
		}

		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			utils.SendErr(w, http.StatusBadRequest, "invalid request")
			return
		}

		body = strings.TrimSpace(p.Body)

		for _, t := range p.Tags {
			t = strings.ToLower(strings.TrimSpace(t))
			if t != "" {
				tags = append(tags, t)
			}
		}

		media = p.Media
	}

	if body == "" && len(media) == 0 {
		utils.SendErr(w, http.StatusBadRequest, "post must include text or image")
		return
	}

	post := models.Post{
		ID:           primitive.NewObjectID(),
		AuthorID:     userID,
		Body:         body,
		Tags:         tags,
		Media:        media,
		Scope:        "global",
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		LikeCount:    0,
		CommentCount: 0,
	}

	if _, err := Post.InsertOne(r.Context(), post); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to create post")
		return
	}

	utils.SendSuccess(w, "post created", post)
}

// GET /api/posts?author_id=<hex|me>&page=1&limit=10
// Adds lightweight author info into each item: author_name, author_avatar, can_delete
func GetPosts(w http.ResponseWriter, r *http.Request) {
	page, limit := 1, 10
	if v := r.URL.Query().Get("page"); v != "" {
		if n, err := strconvAtoiSafe(v); err == nil && n > 0 {
			page = n
		}
	}
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconvAtoiSafe(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}

	filter := bson.M{"is_active": true}

	// author filter (supports "me")
	if a := strings.TrimSpace(r.URL.Query().Get("author_id")); a != "" {
		if a == "me" {
			if uid := r.Context().Value(middleware.UserIDKey); uid != nil {
				if me, err := primitive.ObjectIDFromHex(uid.(string)); err == nil {
					filter["author_id"] = me
				}
			}
		} else if oid, err := primitive.ObjectIDFromHex(a); err == nil {
			filter["author_id"] = oid
		}
	}

	// base find with pagination
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit))

	cur, err := Post.Find(r.Context(), filter, opts)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch posts")
		return
	}
	defer cur.Close(r.Context())

	var items []models.Post
	if err := cur.All(r.Context(), &items); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to decode posts")
		return
	}

	// attach minimal author info (username, avatar) and can_delete
	var currentUID primitive.ObjectID
	if uid := r.Context().Value(middleware.UserIDKey); uid != nil {
		_ = currentUID.UnmarshalText([]byte(uid.(string)))
	}

	type view struct {
		models.Post `bson:",inline"`
		AuthorName  string `json:"author_name,omitempty"`
		AuthorAvatar string `json:"author_avatar,omitempty"`
		CanDelete   bool   `json:"can_delete"`
	}

	out := make([]view, 0, len(items))
	for _, p := range items {
		var user models.User
		_ = User.FindOne(r.Context(), bson.M{"_id": p.AuthorID}).Decode(&user)

		v := view{
			Post:         p,
			AuthorName:   user.Username,
			AuthorAvatar: user.Avatar, // safe even if empty
			CanDelete:    (currentUID != primitive.NilObjectID && currentUID == p.AuthorID),
		}
		out = append(out, v)
	}

	total, _ := Post.CountDocuments(r.Context(), filter)
	resp := map[string]interface{}{
		"items": out,
		"page":  page,
		"limit": limit,
		"total": total,
		"pages": int((total + int64(limit) - 1) / int64(limit)),
	}
	utils.SendSuccess(w, "ok", resp)
}

func getAndSlice(filter bson.M) []bson.M {
	v, ok := filter["$and"]; 
	if ok {
		arr, ok := v.([]bson.M); 
		if ok {
			return arr
		}
	}
	return []bson.M{}
}
// GetPostByID - GET /api/posts/{id}
// func GetPostByID(w http.ResponseWriter, r *http.Request) {
	// vars := mux.Vars(r)
	// id := vars["_id"]
	// if id == "" {
		// utils.SendErr(w, http.StatusBadRequest, "post id required")
		// return
	// }
	// objID, err := primitive.ObjectIDFromHex(id)
	// if err != nil {
		// utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		// return
	// }
// 
	// ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer cancel()
// 
	// var post models.Post
	// err = Post.FindOne(ctx, bson.M{"_id": objID, "is_active": true}).Decode(&post)
	// if err != nil {
		// utils.SendErr(w, http.StatusNotFound, "post not found")
		// return
	// }
// 
	// Block check: if authenticated user is blocked by author or blocks author, hide existence
	// uidCtx := r.Context().Value(middleware.UserIDKey)
	// if uidCtx != nil {
		// userHex := uidCtx.(string)
		// userOID, _ := primitive.ObjectIDFromHex(userHex)
		// blocked, _ := isBlockedBetween(r.Context(), userOID, post.AuthorID)
		// if blocked {
			// utils.SendErr(w, http.StatusNotFound, "you are blocked")
			// return
		// }
	// }
// 
	// utils.SendSuccess(w, "ok", post)
// }
// 
// UpdatePost - PATCH /api/posts/{id}
// Author OR admin can update. Fields editable: title, body, media, tags, is_nsfw
func UpdatePost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["_id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "post id required")
		return
	}
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		return
	}

	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userHex := uidCtx.(string)
	userOID, _ := primitive.ObjectIDFromHex(userHex)

	// fetch post to check ownership
	var post models.Post
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	if err := Post.FindOne(ctx, bson.M{"_id": objID}).Decode(&post); err != nil {
		utils.SendErr(w, http.StatusNotFound, "post not found")
		return
	}

	// allow update if author OR admin
	roleCtx := r.Context().Value(middleware.RoleKey)
	isAdmin := roleCtx != nil && roleCtx.(string) == "admin"
	if post.AuthorID != userOID && !isAdmin {
		utils.SendErr(w, http.StatusForbidden, "only author or admin can edit post")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Remove immutable / protected fields
	delete(updates, "author_id")
	delete(updates, "_id")
	delete(updates, "created_at")
	delete(updates, "like_count")
	delete(updates, "comment_count")

	// normalize tags if present
	// MongoDB stores tags as an array of strings.
    // But when you fetch/update data, sometimes tags might come in as []interface{} (generic slice of     “anything”).
    // So this code converts that into a clean []string with lowercase, trimmed values.
	if t, ok := updates["tags"].([]interface{}); ok {
		out := []string{}
		for _, v := range t {
			if s, ok := v.(string); ok {
				s = strings.TrimSpace(strings.ToLower(s))
				if s != "" {
					out = append(out, s)
				}
			}
		}
		updates["tags"] = out
	}

	now := time.Now().UTC()
	updates["updated_at"] = now
	updates["edited"] = true

	ctx2, cancel2 := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel2()
	_, err = Post.UpdateOne(ctx2, bson.M{"_id": objID}, bson.M{"$set": updates})
	if err != nil {
		log.Println("UpdatePost update error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to update post")
		return
	}

	utils.SendSuccess(w, "post updated", nil)
}

// DeletePost - DELETE /api/posts/{id} (soft delete)
func DeletePost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["_id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "post id required")
		return
	}
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		return
	}

	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userHex := uidCtx.(string)
	userOID, _ := primitive.ObjectIDFromHex(userHex)

	// fetch post to check ownership
	var post models.Post
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	if err := Post.FindOne(ctx, bson.M{"_id": objID}).Decode(&post); err != nil {
		utils.SendErr(w, http.StatusNotFound, "post not found")
		return
	}

	// allow delete if author OR admin
	roleCtx := r.Context().Value(middleware.RoleKey)
	isAdmin := roleCtx != nil && roleCtx.(string) == "admin"
	if post.AuthorID != userOID && !isAdmin {
		utils.SendErr(w, http.StatusForbidden, "only author or admin can delete post")
		return
	}

	// soft-delete
	ctx2, cancel2 := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel2()
	_, err = Post.UpdateOne(ctx2, bson.M{"_id": objID}, bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now().UTC()}})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to delete post")
		return
	}

	utils.SendSuccess(w, "post deleted", nil)
}

// TogglePin - POST /api/admin/posts/{id}/pin  (admin only)
func TogglePin(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["_id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "post id required")
		return
	}
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		return
	}
	// accept optional body { "pinned": true } else toggle
	var req struct {
		Pinned *bool `json:"pinned,omitempty"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	var post models.Post
	if err := Post.FindOne(ctx, bson.M{"_id": objID}).Decode(&post); err != nil {
		utils.SendErr(w, http.StatusNotFound, "post not found")
		return
	}

	newVal := !post.IsPinned
	if req.Pinned != nil {
		newVal = *req.Pinned
	}

	_, err = Post.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"is_pinned": newVal, "updated_at": time.Now().UTC()}})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to update pinned status")
		return
	}
	if newVal {
		utils.SendSuccess(w, "post pinned", nil)
	} else {
		utils.SendSuccess(w, "post unpinned", nil)
	}
}

// ToggleFeature - POST /api/admin/posts/{id}/feature  (admin only)
func ToggleFeature(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["_id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "post id required")
		return
	}
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		return
	}
	rolectx:= r.Context().Value(middleware.RoleKey)
	role,ok:= rolectx.(string)

	if !ok || role !="admin"{
		utils.SendErr(w, http.StatusForbidden, "only admin can set featured")
		return
	}
	var req struct {
		Featured *bool `json:"featured,omitempty"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	var post models.Post
	if err := Post.FindOne(ctx, bson.M{"_id": objID}).Decode(&post); err != nil {
		utils.SendErr(w, http.StatusNotFound, "post not found")
		return
	}
    
	newVal := !post.IsFeatured
	if req.Featured != nil {
		newVal = *req.Featured
	}

	_, err = Post.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"is_featured": newVal, "updated_at": time.Now().UTC()}})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to update featured status")
		return
	}
	if newVal {
		utils.SendSuccess(w, "post featured", nil)
	} else {
		utils.SendSuccess(w, "post unfeatured", nil)
	}
}

// ToggleLock - POST /api/admin/posts/{id}/lock  (admin only)
func ToggleLock(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["_id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "post id required")
		return
	}
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		return
	}
	rolectx:= r.Context().Value(middleware.RoleKey)
    role,ok:= rolectx.(string)
	if !ok || role !="admin"{
	utils.SendErr(w, http.StatusForbidden, "only admin can set lock")
	return
}
	var req struct {
		Lock *bool `json:"lock,omitempty"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	var post models.Post
	if err := Post.FindOne(ctx, bson.M{"_id": objID}).Decode(&post); err != nil {
		utils.SendErr(w, http.StatusNotFound, "post not found")
		return
	}

	newVal := !post.IsLocked
	if req.Lock != nil {
		newVal = *req.Lock
	}

	_, err = Post.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"is_locked": newVal, "updated_at": time.Now().UTC()}})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to update lock status")
		return
	}
	if newVal {
		utils.SendSuccess(w, "post locked", nil)
	} else {
		utils.SendSuccess(w, "post unlocked", nil)
	}
}

// --------------------- Helper functions ---------------------

// getBlockedAuthorIDs returns a list of author IDs to exclude for currentUserHex.
// It finds (a) users current user blocked and (b) users who blocked current user.
// in below func we only cared about key therefore to ignore value we used empty struct{}	
// we only cared about objectids their for we use empty struct since we dont have any use for value, and here excludeMap is of type map which store data in key value pair and empty struct use 0 memory

// question can arise insted of using map we directly stored objectIds of authors in slice?
// answer:= if we used slice directly You have to scan each element until you find it.Time complexity = O(n)
// if we use map it Check if user exists:
// _, exists := excludeMap[someID]
// Go directly jumps to the key in the map.
// Time complexity = O(1) → very fast.

// and 
// answer:=
// If we used a slice ([]primitive.ObjectID):
// Every time we add a blocked user, we’d risk duplicates.
// Example: If multiple block records exist, same user ID may get added again.
// Then we’d need extra logic to remove duplicates (looping, checking, etc).
// If we use a map[primitive.ObjectID]struct{}:
// Keys in a map are always unique.
// Writing again with the same key just overwrites → no duplicates, automatically handled.
// Empty struct{} is used because we don’t care about the value (saves memory vs bool).

func getBlockedAuthorIDs(ctx context.Context, currentUserHex string) ([]primitive.ObjectID, error) {
	if currentUserHex == "" {
		return nil, nil
	}
	uid, err := primitive.ObjectIDFromHex(currentUserHex)
	if err != nil {
		return nil, err
	}
	// find blocks where blocker==uid or blocked==uid
	cur, err := Block.Find(ctx, bson.M{"$or": bson.A{
		bson.M{"blocker": uid},
		bson.M{"blocked": uid},
	}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	excludeMap := map[primitive.ObjectID]struct{}{}
	for cur.Next(ctx) {
		var b models.Block
		if err := cur.Decode(&b); err == nil {
			// if current user blocked someone -> exclude that someone
			if b.Blocker == uid {
				// here it is like we are pushing the key and value to map excludeMap[key]=value in place of value we use struct{}{} because we dont want value therefore we used empty struct in first place so we are pushing the id in map by doing this 
				excludeMap[b.Blocked] = struct{}{}
			}
			// if someone blocked current user -> exclude that someone (they are author)
			if b.Blocked == uid {
				excludeMap[b.Blocker] = struct{}{}
			}
		}
	}
	out := make([]primitive.ObjectID, 0, len(excludeMap))
	for k := range excludeMap {
		out = append(out, k)
	}
	return out, nil
}

// isBlockedBetween returns true if either a blocked b or b blocked a.
// func isBlockedBetween(ctx context.Context, a, b primitive.ObjectID) (bool, error) {
	// if a.IsZero() || b.IsZero() {
		// return false, nil
	// }
	// count, err := Block.CountDocuments(ctx, bson.M{"$or": bson.A{
		// bson.M{"blocker": a, "blocked": b},
		// bson.M{"blocker": b, "blocked": a},
	// }})
	// if err != nil {
		// return false, err
	// }
	// return count > 0, nil
// }
// 


func GetPostByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["_id"] // make sure your route uses {id}
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "post id required")
		return
	}
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid post id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	var post models.Post
	err = Post.FindOne(ctx, bson.M{"_id": objID, "is_active": true}).Decode(&post)
	if err != nil {
		// Distinguish "not found" from "db error"
		if err == mongo.ErrNoDocuments {
			log.Println("GetPostByID: post not found in DB for id:", id)
			utils.SendErr(w, http.StatusNotFound, "post not found")
			return
		}
		// real DB error (timeout, network, etc.)
		log.Println("GetPostByID: DB error finding post:", err)
		utils.SendErr(w, http.StatusInternalServerError, "database error")
		return
	}

	// Debug: log who the server thinks is calling
	uidCtx := r.Context().Value(middleware.UserIDKey)
	roleCtx := r.Context().Value(middleware.RoleKey)
	log.Println("GetPostByID - request for post:", id, "by user:", uidCtx, "role:", roleCtx)

	// Block check
	if uidCtx != nil {
		userHex, ok := uidCtx.(string)
		if ok && userHex != "" {
			userOID, err := primitive.ObjectIDFromHex(userHex)
			if err != nil {
				log.Println("GetPostByID: invalid user id in context:", userHex)
			} else {
				blocked, err := isBlockedBetween(ctx, userOID, post.AuthorID)
				if err != nil {
					log.Println("GetPostByID: block check error:", err)
					utils.SendErr(w, http.StatusInternalServerError, "server error")
					return
				}
				if blocked {
					log.Println("GetPostByID: access denied - blocked: viewer", userHex, "author", post.AuthorID.Hex())
					utils.SendErr(w, http.StatusNotFound, "post not found")
					return
				}
			}
		}
	}

	utils.SendSuccess(w, "ok", post)
}

func isBlockedBetween(ctx context.Context, a, b primitive.ObjectID) (bool, error) {
	// if either id is zero, treat as no-block (defensive)
	if a.IsZero() || b.IsZero() {
		return false, nil
	}

	filter := bson.M{
		"$or": bson.A{
			bson.M{"blocker": a, "blocked": b},
			bson.M{"blocker": b, "blocked": a},
		},
	}
	count, err := Block.CountDocuments(ctx, filter)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

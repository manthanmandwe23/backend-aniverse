package controllers

import (
	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"
	"context"
	"encoding/json"

	"math"
	"net/http"
	"strconv"
	"strings"

	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ✅ Create new community (creator/admin)
func CreateCommunity(w http.ResponseWriter, r *http.Request) {
	userHex := r.Context().Value(middleware.UserIDKey).(string)
	creatorID, _ := primitive.ObjectIDFromHex(userHex)

	var payload struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Tags        []string `json:"tags"`
		// AnimeID     string   `json:"anime_id,omitempty"`
		IsPrivate   bool     `json:"is_private"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid input")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	// check if name already exists
	count, _ := Community.CountDocuments(ctx, bson.M{"name": strings.ToLower(payload.Name)})
	if count > 0 {
		utils.SendErr(w, http.StatusConflict, "community name already exists")
		return
	}

	// var animeOID *primitive.ObjectID
	// if payload.AnimeID != "" {
		// id, err := primitive.ObjectIDFromHex(payload.AnimeID)
		// if err == nil {
			// animeOID = &id
		// }
	// }

	community := models.Community{
		ID:          primitive.NewObjectID(),
		Name:        strings.TrimSpace(payload.Name),
		Description: payload.Description,
		Tags:        payload.Tags,
		// AnimeID:     animeOID,
		CreatedBy:   creatorID,
		Members:     []primitive.ObjectID{creatorID},
		MemberCount: 1,
		IsPrivate:   payload.IsPrivate,
		IsFeatured:  false,
		CreatedAt:   time.Now(),
	}

	_, err := Community.InsertOne(ctx, community)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to create community")
		return
	}

	utils.SendSuccess(w, "community created", community)
}

// GetCommunityByID - GET /api/communities/{id}
func GetCommunityByID(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    commOID, err := primitive.ObjectIDFromHex(id)
    if err != nil { utils.SendErr(w, http.StatusBadRequest, "invalid id"); return }

    ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
    defer cancel()

    var c models.Community
    if err := Community.FindOne(ctx, bson.M{"_id": commOID}).Decode(&c); err != nil {
        utils.SendErr(w, http.StatusNotFound, "not found"); return
    }

    // authoritative count
    mc := int64(len(c.Members))

    var isMember bool
    if v := r.Context().Value(middleware.UserIDKey); v != nil {
        uid, _ := primitive.ObjectIDFromHex(v.(string))
        for _, m := range c.Members {
            if m == uid { isMember = true; break }
        }
    }

    utils.SendSuccess(w, "ok", map[string]any{
        "id":           c.ID.Hex(),
        "name":         c.Name,
        "description":  c.Description,
        "tags":         c.Tags,
        "member_count": mc,
        "is_private":   c.IsPrivate,
        "isMember":     isMember,
    })
}

// ✅ Fetch communities (search, tag, pagination)
func GetAllCommunities(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	tag := r.URL.Query().Get("tag")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page, limit := 1, 10
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}
	skip := (page - 1) * limit

	filter := bson.M{}
	if search != "" {
		filter["name"] = bson.M{"$regex": search, "$options": "i"}
	}
	if tag != "" {
		filter["tags"] = tag
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetSkip(int64(skip)).SetLimit(int64(limit))
	cur, err := Community.Find(ctx, filter, opts)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch communities")
		return
	}
	defer cur.Close(ctx)

	var communities []models.Community
	if err := cur.All(ctx, &communities); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "decode error")
		return
	}

	total, _ := Community.CountDocuments(ctx, filter)

	utils.SendSuccess(w, "ok", map[string]interface{}{
		"items": communities,
		"page":  page,
		"limit": limit,
		"total": total,
		"pages": int(math.Ceil(float64(total) / float64(limit))),
	})
}

// ✅ Join a community
// func JoinCommunity(w http.ResponseWriter, r *http.Request) {
	// communityID := mux.Vars(r)["id"]
	// userHex := r.Context().Value(middleware.UserIDKey).(string)
	// userID, _ := primitive.ObjectIDFromHex(userHex)
	// commOID, err := primitive.ObjectIDFromHex(communityID)
	// if err != nil {
		// utils.SendErr(w, http.StatusBadRequest, "invalid community id")
		// return
	// }
// 
	// ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer cancel()
// 
	// update := bson.M{
		// "$addToSet": bson.M{"members": userID},
		// "$inc":      bson.M{"member_count": 1},
	// }
	// update := bson.M{
//   "$addToSet": bson.M{"members": userID},
// }
// 
// 
	// _, err = Community.UpdateByID(ctx, commOID, update)
	// if err != nil {
		// utils.SendErr(w, http.StatusInternalServerError, "join failed")
		// return
	// }
// 
	// Concurrent notification
	// go CreateNotification(
		// userID, commOID, "join", "You joined a community", "in-app", &commOID,
	// )
// 
	// utils.SendSuccess(w, "joined community", nil)
// }



// ✅ Leave a community
// func LeaveCommunity(w http.ResponseWriter, r *http.Request) {
	// communityID := mux.Vars(r)["id"]
	// userHex := r.Context().Value(middleware.UserIDKey).(string)
	// userID, _ := primitive.ObjectIDFromHex(userHex)
	// commOID, err := primitive.ObjectIDFromHex(communityID)
	// if err != nil {
		// utils.SendErr(w, http.StatusBadRequest, "invalid community id")
		// return
	// }
// 
	// ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer cancel()
// 
	// update := bson.M{
		// "$pull": bson.M{"members": userID},
		// "$inc":  bson.M{"member_count": -1},
	// }
// 
	// _, err = Community.UpdateByID(ctx, commOID, update)
	// if err != nil {
		// utils.SendErr(w, http.StatusInternalServerError, "leave failed")
		// return
	// }
// 
	// utils.SendSuccess(w, "left community", nil)
// }
// 
// ✅ Admin: update community (description, featured)
func UpdateCommunity(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	commOID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid id")
		return
	}

	var payload struct {
		Description string `json:"description"`
		IsFeatured  bool   `json:"is_featured"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid input")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	update := bson.M{"$set": bson.M{
		"description": payload.Description,
		"is_featured": payload.IsFeatured,
		"updated_at":  time.Now(),
	}}

	_, err = Community.UpdateByID(ctx, commOID, update)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "update failed")
		return
	}

	utils.SendSuccess(w, "community updated", nil)
}
// 

// ✅ Join a community (corrected)

func JoinCommunity(w http.ResponseWriter, r *http.Request) {
    communityID := mux.Vars(r)["id"]
    userHex := r.Context().Value(middleware.UserIDKey).(string)
    userID, _ := primitive.ObjectIDFromHex(userHex)
    commOID, err := primitive.ObjectIDFromHex(communityID)
    if err != nil { utils.SendErr(w, http.StatusBadRequest, "invalid community id"); return }

    ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
    defer cancel()

    // 1) try add
    res, err := Community.UpdateOne(ctx,
        bson.M{"_id": commOID},
        bson.M{"$addToSet": bson.M{"members": userID}},
    )
    if err != nil { utils.SendErr(w, http.StatusInternalServerError, "join failed"); return }

    // 2) only if actually modified, fix member_count
    if res.ModifiedCount > 0 {
        // recompute exact count (safe & correct)
        var c models.Community
        _ = Community.FindOne(ctx, bson.M{"_id": commOID}).Decode(&c)
        _, _ = Community.UpdateByID(ctx, commOID, bson.M{"$set": bson.M{"member_count": int64(len(c.Members))}})
        go CreateNotification(userID, commOID, "join", "You joined a community", "in-app", &commOID)
    }

    utils.SendSuccess(w, "joined community", nil)
}

// ✅ Leave a community (corrected)
func LeaveCommunity(w http.ResponseWriter, r *http.Request) {
    communityID := mux.Vars(r)["id"]
    userHex := r.Context().Value(middleware.UserIDKey).(string)
    userID, _ := primitive.ObjectIDFromHex(userHex)
    commOID, err := primitive.ObjectIDFromHex(communityID)
    if err != nil { utils.SendErr(w, http.StatusBadRequest, "invalid community id"); return }

    ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
    defer cancel()

    res, err := Community.UpdateOne(ctx,
        bson.M{"_id": commOID},
        bson.M{"$pull": bson.M{"members": userID}},
    )
    if err != nil { utils.SendErr(w, http.StatusInternalServerError, "leave failed"); return }

    if res.ModifiedCount > 0 {
        var c models.Community
        _ = Community.FindOne(ctx, bson.M{"_id": commOID}).Decode(&c)
        _, _ = Community.UpdateByID(ctx, commOID, bson.M{"$set": bson.M{"member_count": int64(len(c.Members))}})
    }

    utils.SendSuccess(w, "left community", nil)
}

// ✅ Delete community (admin only)
func DeleteCommunity(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	commOID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	_, err = Community.DeleteOne(ctx, bson.M{"_id": commOID})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "delete failed")
		return
	}

	utils.SendSuccess(w, "community deleted", nil)
}

// IsUserMemberOfCommunity checks if userID is a member of community commOID
func IsUserMemberOfCommunity(ctx context.Context, userOID, commOID primitive.ObjectID) (bool, error) {
	var comm models.Community
	err := Community.FindOne(ctx, bson.M{"_id": commOID}).Decode(&comm)
	if err != nil {
		return false, err
	}

	// if community is public anyone can post/view
	if !comm.IsPrivate {
		return true, nil
	}

	// check membership
	for _, m := range comm.Members {
		if m == userOID {
			return true, nil
		}
	}
	return false, nil
}












































































































 









































































































































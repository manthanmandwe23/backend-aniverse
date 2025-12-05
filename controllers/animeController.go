package controllers

import (
	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"
	"context"
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const animeTimeoutSeconds = 10

// CreateAnime - POST /api/admin/anime
// func CreateAnime(w http.ResponseWriter, r *http.Request) {
// 
	// rolectx:= r.Context().Value(middleware.RoleKey)
    // if rolectx!="admin"{
	    // utils.SendErr(w, http.StatusUnauthorized, "only admin can create anime")
	    // return
    // }
	// var anime models.Anime
	// if err := json.NewDecoder(r.Body).Decode(&anime); err != nil {
		// utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		// return
	// }
// 
	// anime.ID = primitive.NewObjectID()
	// anime.CreatedAt = time.Now()
// 
	// ctx, cancel := context.WithTimeout(r.Context(), animeTimeoutSeconds*time.Second)
	// defer cancel()
// 
	// if _, err := Anime.InsertOne(ctx, anime); err != nil {
		// utils.SendErr(w, http.StatusInternalServerError, "failed to create anime")
		// return
	// }
// 
	// utils.SendSuccess(w, "anime created", anime)
// }

// controllers/anime.go
func CreateAnime(w http.ResponseWriter, r *http.Request) {
    // admin only (you already wrap with middleware, this is a belt-and-suspenders check)
    if role, _ := r.Context().Value(middleware.RoleKey).(string); role != "admin" {
        utils.SendErr(w, http.StatusUnauthorized, "only admin can create anime")
        return
    }

    ctx, cancel := context.WithTimeout(r.Context(), animeTimeoutSeconds*time.Second)
    defer cancel()

    // Accept both multipart (file upload) and JSON
    contentType := r.Header.Get("Content-Type")

    // Collect fields
    var (
        title, synopsis, imageURL, trailerURL string
        featured bool
        tags []string
    )

    // If multipart: fields + optional file "poster"
    if strings.HasPrefix(contentType, "multipart/form-data") {
        if err := r.ParseMultipartForm(20 << 20); err != nil {
            utils.SendErr(w, http.StatusBadRequest, "invalid form data")
            return
        }
        title      = r.FormValue("title")
        synopsis   = r.FormValue("synopsis")
        imageURL   = r.FormValue("image_url")     // optional fallback if no file
        trailerURL = r.FormValue("trailer_url")
        featured   = r.FormValue("featured") == "true"

        // save uploaded poster if provided
        if file, header, err := r.FormFile("poster"); err == nil {
            defer file.Close()
            if err := os.MkdirAll("./uploads/anime", 0755); err != nil {
                utils.SendErr(w, http.StatusInternalServerError, "server error")
                return
            }
            ext := filepath.Ext(header.Filename)
            name := primitive.NewObjectID().Hex() + ext
            dst := filepath.Join("./uploads/anime", name)
            out, err := os.Create(dst)
            if err != nil {
                utils.SendErr(w, http.StatusInternalServerError, "failed to save file")
                return
            }
            defer out.Close()
            if _, err := io.Copy(out, file); err != nil {
                utils.SendErr(w, http.StatusInternalServerError, "failed to save file")
                return
            }
            imageURL = "/uploads/anime/" + name
        }
    } else {
        // JSON body
        var in struct {
            Title      string   `json:"title"`
            Synopsis   string   `json:"synopsis"`
            ImageURL   string   `json:"image_url"`  // poster URL
            Poster     string   `json:"poster"`     // allow either name
            TrailerURL string   `json:"trailer_url"`
            Featured   *bool    `json:"featured"`
            Tags       []string `json:"tags"`
        }
        if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
            utils.SendErr(w, http.StatusBadRequest, "invalid request body")
            return
        }
        title = in.Title
        synopsis = in.Synopsis
        imageURL = firstNonEmpty(in.Poster, in.ImageURL)
        trailerURL = in.TrailerURL
        if in.Featured != nil { featured = *in.Featured }
        tags = in.Tags
    }

    if strings.TrimSpace(title) == "" {
        utils.SendErr(w, http.StatusBadRequest, "title is required")
        return
    }
    time := time.Now()
    // Build document (adapt field names to your models.Anime)
    anime := models.Anime{
        ID:         primitive.NewObjectID(),
        Title:      title,
        Synopsis:   synopsis,
        Image:      imageURL,   // <— store the image URL here
        TrailerURL: trailerURL,
        Featured:   featured,
        Tags:       tags,
        CreatedAt:  time,
        UpdatedAt: &time,
    }

    if _, err := Anime.InsertOne(ctx, anime); err != nil {
        utils.SendErr(w, http.StatusInternalServerError, "failed to create anime")
        return
    }
    utils.SendSuccess(w, "anime created", anime)
}

func firstNonEmpty(v ...string) string {
    for _, s := range v {
        if strings.TrimSpace(s) != "" { return s }
    }
    return ""
}


// GetAllAnime - GET /api/anime?search=...&tag=...&page=1&limit=10


func GetAllAnime(w http.ResponseWriter, r *http.Request) {
	// imports required at top of file (add if missing):
	// "context"
	// "log"
	// "math"
	// "strconv"
	// "strings"
	// "time"

	search := strings.TrimSpace(r.URL.Query().Get("search"))
	tagParam := strings.TrimSpace(r.URL.Query().Get("tags")) // you said you use "tags"
	studio := strings.TrimSpace(r.URL.Query().Get("studio"))
	featured := strings.TrimSpace(r.URL.Query().Get("featured"))
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	sortField := r.URL.Query().Get("sort")
	sortOrder := r.URL.Query().Get("order")

	// pagination defaults
	page := 1
	limit := 10
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}
	skip := (page - 1) * limit

	// baseFilter holds required (AND) filters like featured
	baseFilter := bson.M{}
	if featured == "true" {
		baseFilter["featured"] = true
	}

	// Build OR conditions from search, tags, studio
	var orConds []bson.M

	if search != "" {
		orConds = append(orConds, bson.M{"title": bson.M{"$regex": search, "$options": "i"}})
	}

	if tagParam != "" {
		parts := strings.Split(tagParam, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(strings.ToLower(parts[i]))
		}
		// Use $in so any doc whose tags array contains one of these values matches.
		orConds = append(orConds, bson.M{"tags": bson.M{"$in": parts}})
	}

	if studio != "" {
		orConds = append(orConds, bson.M{"studio": bson.M{"$regex": studio, "$options": "i"}})
	}

	// Compose final filter
	var filter bson.M
	if len(orConds) > 0 && len(baseFilter) > 0 {
		filter = bson.M{
			"$and": []bson.M{
				baseFilter,
				{"$or": orConds},
			},
		}
	} else if len(orConds) > 0 {
		filter = bson.M{"$or": orConds}
	} else {
		// only base filters (may be empty -> match all)
		filter = baseFilter
	}

	// Sorting
	sort := bson.D{{Key: "created_at", Value: -1}}
	if sortField != "" {
		order := -1
		if strings.ToLower(sortOrder) == "asc" {
			order = 1
		}
		sort = bson.D{{Key: sortField, Value: order}}
	}

	// DEBUG (optional)
	log.Printf("GetAllAnime filter=%+v sort=%+v skip=%d limit=%d\n", filter, sort, skip, limit)

	// DB query
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	opts := options.Find().SetSort(sort).SetSkip(int64(skip)).SetLimit(int64(limit))
	cur, err := Anime.Find(ctx, filter, opts)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch anime")
		return
	}
	defer cur.Close(ctx)

	var animes []models.Anime
	if err := cur.All(ctx, &animes); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to decode anime list")
		return
	}

	total, _ := Anime.CountDocuments(ctx, filter)

	utils.SendSuccess(w, "ok", map[string]interface{}{
		"items": animes,
		"page":  page,
		"limit": limit,
		"total": total,
		"pages": int(math.Ceil(float64(total) / float64(limit))),
	})
}


// GetAnimeByID - GET /api/anime/{id}
func GetAnimeByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "anime id required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid anime id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), animeTimeoutSeconds*time.Second)
	defer cancel()

	var anime models.Anime
	if err := Anime.FindOne(ctx, bson.M{"_id": objID}).Decode(&anime); err != nil {
		if err == mongo.ErrNoDocuments {
			utils.SendErr(w, http.StatusNotFound, "anime not found")
			return
		}
		utils.SendErr(w, http.StatusInternalServerError, "database error")
		return
	}

	utils.SendSuccess(w, "ok", anime)
}

// UpdateAnime - PATCH /api/admin/anime/{id}
func UpdateAnime(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "anime id required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid anime id")
		return
	}

	rolectx := r.Context().Value(middleware.RoleKey)
	role := rolectx.(string)
	if role != "admin" {
		utils.SendErr(w, http.StatusUnauthorized, "only admins can update anime")
		return
	}

	var req struct {
		Title        string      `bson:"title,omitempty" json:"title,omitempty"`
		Synopsis     string      `bson:"synopsis,omitempty" json:"synopsis,omitempty"`
		Studio       string      `bson:"studio,omitempty" json:"studio,omitempty"`
		TrailerURL   string      `bson:"trailer_url,omitempty" json:"trailer_url,omitempty"`
		ReleaseDates []time.Time `bson:"release_dates,omitempty" json:"release_dates,omitempty"`
		Tags         []string    `bson:"tags,omitempty" json:"tags,omitempty"`
		Featured     bool        `bson:"featured,omitempty" json:"featured,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), animeTimeoutSeconds*time.Second)
	defer cancel()

	update := bson.M{}
	if req.Title != "" {
		update["title"] = req.Title
	}
	if req.Synopsis != "" {
		update["synopsis"] = req.Synopsis
	}
	if req.Studio != "" {
		update["studio"] = req.Studio
	}
	if req.TrailerURL != "" {
		update["trailer_url"] = req.TrailerURL
	}
	if req.ReleaseDates != nil {
		update["release_dates"] = req.ReleaseDates
	}
	if req.Tags != nil {
		update["tags"] = req.Tags
	}
	// always update featured (so false works too)
	update["featured"] = req.Featured
	update["updated_at"] = time.Now()

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updated models.Anime

	err = Anime.FindOneAndUpdate(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": update},
		opts,
	).Decode(&updated)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			utils.SendErr(w, http.StatusNotFound, "anime not found")
			return
		}
		utils.SendErr(w, http.StatusInternalServerError, "failed to update anime")
		return
	}

	utils.SendSuccess(w, "anime updated", updated)
}

// DeleteAnime - DELETE /api/admin/anime/{id}
func DeleteAnime(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "anime id required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid anime id")
		return
	}

	rolectx:= r.Context().Value(middleware.RoleKey)
	role:=rolectx.(string)
	if role!="admin"{
		utils.SendErr(w, http.StatusUnauthorized, "only admin can delete anime")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), animeTimeoutSeconds*time.Second)
	defer cancel()

	var deleted models.Anime
	err = Anime.FindOneAndDelete(ctx, bson.M{"_id": objID}).Decode(&deleted)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			utils.SendErr(w, http.StatusNotFound, "anime not found")
			return
		}
		utils.SendErr(w, http.StatusInternalServerError, "failed to delete anime")
		return
	}

	utils.SendSuccess(w, "anime deleted", deleted)
}

// GetFeaturedAnime - GET /api/anime/featured
func GetFeaturedAnime(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), animeTimeoutSeconds*time.Second)
	defer cancel()

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(10)

	cur, err := Anime.Find(ctx, bson.M{"featured": true}, opts)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch featured anime")
		return
	}
	defer cur.Close(ctx)

	var featured []models.Anime
	if err := cur.All(ctx, &featured); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to decode featured anime")
		return
	}

	utils.SendSuccess(w, "ok", featured)
}

// ToggleFeaturedAnime - PATCH /api/admin/anime/{id}/feature
func ToggleFeaturedAnime(w http.ResponseWriter, r *http.Request) {
	type toggleReq struct {
		Featured *bool `json:"featured,omitempty"`
	}

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "anime id required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid anime id")
		return
	}

	rolectx:=r.Context().Value(middleware.RoleKey)
role:=rolectx.(string)
if role!="admin"{
	utils.SendErr(w, http.StatusUnauthorized, "only admin can do mark featured")
	return
}

	var req toggleReq
	_ = json.NewDecoder(r.Body).Decode(&req) // ignore decode error

	ctx, cancel := context.WithTimeout(r.Context(), animeTimeoutSeconds*time.Second)
	defer cancel()

	now := time.Now()

	if req.Featured != nil {
		_, err := Anime.UpdateOne(ctx, bson.M{"_id": objID},
			bson.M{"$set": bson.M{"featured": *req.Featured, "updated_at": now}},
		)
		if err != nil {
			utils.SendErr(w, http.StatusInternalServerError, "failed to update featured status")
			return
		}
		if *req.Featured {
			utils.SendSuccess(w, "anime marked as featured", nil)
		} else {
			utils.SendSuccess(w, "anime unmarked as featured", nil)
		}
		return
	}

	var anime models.Anime
	if err := Anime.FindOne(ctx, bson.M{"_id": objID}).Decode(&anime); err != nil {
		if err == mongo.ErrNoDocuments {
			utils.SendErr(w, http.StatusNotFound, "anime not found")
			return
		}
		utils.SendErr(w, http.StatusInternalServerError, "database error")
		return
	}

	newVal := !anime.Featured
	_, err = Anime.UpdateOne(ctx, bson.M{"_id": objID},
		bson.M{"$set": bson.M{"featured": newVal, "updated_at": now}},
	)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to update featured status")
		return
	}

	if newVal {
		utils.SendSuccess(w, "anime marked as featured", nil)
	} else {
		utils.SendSuccess(w, "anime unmarked as featured", nil)
	}
}

// cur is a MongoDB cursor
// It takes a slice pointer (like &animes)
// 
// It iterates over all documents in the cursor
// 
// It decodes each document into your struct type (models.Anime)
// 
// It fills the slice automatically (using append internally)
// 
// So in short:
// cur.All(ctx, &animes) is like saying:
// “Read everything from this MongoDB cursor and put it inside my slice of Anime.”

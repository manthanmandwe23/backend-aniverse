package controllers

import (
	"context"
	"encoding/json"
	"strings"

	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	// "animecommunityproject/middleware"
	// "animecommunityproject/models"
	"animecommunityproject/utils"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CreateSliderItem - admin only
// Accepts multipart/form-data with optional file "image" OR JSON with { title, subtitle, image_url, link, featured }
// If file is uploaded, it's stored under ./uploads/sliders/<random>.ext and *image* field is set to /uploads/...


func CreateSliderItem(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var imageURL string

	// ✅ Detect multipart file upload
	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err == nil {
			file, header, err := r.FormFile("image")
			if err == nil {
				defer file.Close()

				uploadDir := "./uploads/sliders"
				if err := os.MkdirAll(uploadDir, 0755); err != nil {
					utils.SendErr(w, http.StatusInternalServerError, "server error")
					return
				}

				ext := filepath.Ext(header.Filename)
				filename := primitive.NewObjectID().Hex() + ext
				dstPath := filepath.Join(uploadDir, filename)

				dst, err := os.Create(dstPath)
				if err != nil {
					utils.SendErr(w, http.StatusInternalServerError, "failed to save file")
					return
				}
				defer dst.Close()

				if _, err := io.Copy(dst, file); err != nil {
					utils.SendErr(w, http.StatusInternalServerError, "failed to save file")
					return
				}

				imageURL = "/uploads/sliders/" + filename
			}
		}
	}

	// ✅ Read JSON body too (for direct URL usage)
	type payload struct {
		Title    string `json:"title"`
		Subtitle string `json:"subtitle"`
		ImageURL string `json:"image_url"`
		Link     string `json:"link"`
		Featured *bool  `json:"featured"`
	}

	var p payload
	_ = json.NewDecoder(r.Body).Decode(&p)

	// ✅ If no file uploaded, use JSON image_url
	if imageURL == "" && p.ImageURL != "" {
		imageURL = p.ImageURL
	}

	if imageURL == "" {
		utils.SendErr(w, http.StatusBadRequest, "image is required (upload or url)")
		return
	}

	featured := true
	if p.Featured != nil {
		featured = *p.Featured
	}

	now := time.Now()

	doc := bson.M{
		"title":      p.Title,
		"subtitle":   p.Subtitle,
		"image":      imageURL, // ✅ Correct field
		"link":       p.Link,
		"featured":   featured,
		"created_at": now,
		"updated_at": now,
	}

	res, err := Slider.InsertOne(ctx, doc)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to create slider")
		return
	}

	utils.SendSuccess(w, "slider created", bson.M{"id": res.InsertedID})
}

// GetHomeSlider — fetch visible featured sliders (limit optional)
func GetHomeSlider(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	limit := int64(10)
	cur, err := Slider.Find(ctx, bson.M{"featured": true}, &options.FindOptions{
		Sort:  bson.M{"created_at": -1},
		Limit: &limit,
	})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch slider")
		return
	}
	defer cur.Close(ctx)

	var items []bson.M
	if err := cur.All(ctx, &items); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to decode slider")
		return
	}
	utils.SendSuccess(w, "ok", items)
}

// ToggleFeaturedSlider - admin: set featured true/false (or flip) PATCH /api/admin/slider/{id}/feature
func ToggleFeaturedSlider(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "id required")
		return
	}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid id")
		return
	}

	// read optional JSON { featured: true/false } else flip
	type bodyT struct {
		Featured *bool `json:"featured"`
	}
	var b bodyT
	_ = json.NewDecoder(r.Body).Decode(&b)

	// fetch current
	var curDoc bson.M
	if err := Slider.FindOne(ctx, bson.M{"_id": oid}).Decode(&curDoc); err != nil {
		utils.SendErr(w, http.StatusNotFound, "not found")
		return
	}
	current, _ := curDoc["featured"].(bool)
	newVal := !current
	if b.Featured != nil {
		newVal = *b.Featured
	}

	update := bson.M{"$set": bson.M{"featured": newVal, "updated_at": time.Now()}}
	if _, err := Slider.UpdateOne(ctx, bson.M{"_id": oid}, update); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed update")
		return
	}
	utils.SendSuccess(w, "updated", bson.M{"featured": newVal})
}

// DeleteSliderItem - admin: delete by id, remove local file if present
func DeleteSliderItem(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "id required")
		return
	}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid id")
		return
	}

	var doc bson.M
	if err := Slider.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc); err != nil {
		utils.SendErr(w, http.StatusNotFound, "not found")
		return
	}

	// delete file if local path e.g. /uploads/sliders/xxx.jpg
	if img, ok := doc["image"].(string); ok && img != "" {
		if filepath.HasPrefix(img, "/uploads/") || filepath.HasPrefix(img, "uploads/") {
			local := img
			if local[0] == '/' {
				local = local[1:]
			}
			_ = os.Remove(local) // ignore error
		}
	}

	if _, err := Slider.DeleteOne(ctx, bson.M{"_id": oid}); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "delete failed")
		return
	}
	utils.SendSuccess(w, "deleted", nil)
}

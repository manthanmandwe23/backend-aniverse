package controllers

import (
	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)



// CreateReport - any user can report a post, comment, or user
func CreateReport(w http.ResponseWriter, r *http.Request) {
	userHex := r.Context().Value(middleware.UserIDKey).(string)
	reporterID, _ := primitive.ObjectIDFromHex(userHex)

	var payload struct {
		TargetID   string `json:"target_id"`
		TargetType string `json:"target_type"` // "post" | "comment" | "user"
		Reason     string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid input")
		return
	}

	targetOID, err := primitive.ObjectIDFromHex(payload.TargetID)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid target id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Prevent duplicate reports
	count, _ := Report.CountDocuments(ctx, bson.M{
		"reporter_id": reporterID,
		"target_id":   targetOID,
		"target_type": payload.TargetType,
	})
	if count > 0 {
		utils.SendErr(w, http.StatusConflict, "already reported")
		return
	}

	report := models.Report{
		ReporterID: reporterID,
		TargetID:   targetOID,
		TargetType: payload.TargetType,
		Reason:     payload.Reason,
		Status:     "pending",
		CreatedAt:  time.Now(),
	}

	_, err = Report.InsertOne(ctx, report)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to save report")
		return
	}

	// Notify admins concurrently
	go BroadcastSystemNotificationToAdmins("New report received", "in-app")

	utils.SendSuccess(w, "report submitted", nil)
}

func BroadcastSystemNotificationToAdmins(message, channel string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cur, _ := User.Find(ctx, bson.M{"role": "admin"})
	var admins []models.User
	_ = cur.All(ctx, &admins)

	for _, admin := range admins {
		CreateNotification(admin.ID, primitive.NilObjectID, "system", message, channel, nil)
	}
}

// Admin can view all reports
func GetAllReports(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cur, err := Report.Find(ctx, bson.M{}, opts)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch reports")
		return
	}
	defer cur.Close(ctx)

	var reports []models.Report
	if err := cur.All(ctx, &reports); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "decode error")
		return
	}

	utils.SendSuccess(w, "ok", reports)
}

// Admin updates report status
func UpdateReportStatus(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	reportID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid id")
		return
	}

	var payload struct {
		Status string `json:"status"` // "reviewed" | "rejected"
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid input")
		return
	}

	adminHex := r.Context().Value(middleware.UserIDKey).(string)
	adminID, _ := primitive.ObjectIDFromHex(adminHex)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"status":       payload.Status,
			"reviewed_at":  now,
			"reviewed_by":  adminID,
		},
	}
	_, err = Report.UpdateByID(ctx, reportID, update)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "update failed")
		return
	}

	utils.SendSuccess(w, "report updated", nil)
}

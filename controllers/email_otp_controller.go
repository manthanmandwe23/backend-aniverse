package controllers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"animecommunityproject/models"
	"animecommunityproject/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const otpTTL1 = 10 * time.Minute
const maxOTPAttempts1 = 5
const dbCtxSeconds1 = 10

// SendEmailOtp -> POST /api/setup/send-Email-otp
// Stores OTP doc in Otp collection (models.OTP) and sends email via Resend.
func SendEmailOtp1(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" {
		utils.SendErr(w, http.StatusBadRequest, "email required")
		return
	}

	// generate OTP
	otp, err := utils.GenerateOTP(6)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to generate otp")
		return
	}
	log.Printf("DEV OTP for %s = %s\n", req.Email, otp)

	otpHash, err := utils.HashPassword(otp)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to secure otp")
		return
	}
	expiry := time.Now().Add(otpTTL1)

	// upsert OTP doc (so resends replace previous)
	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds1*time.Minute)
	defer cancel()

	upsert := true
	update := bson.M{
		"$set": bson.M{
			"email":             req.Email,
			"emailOTPHash":      otpHash,
			"emailOTPExpiresAt": expiry,
			"emailOTPAttempts":  0,
			"updatedAt":         time.Now(),
		},
	}
	opts := options.UpdateOptions{Upsert: &upsert}
	if _, err := Otp.UpdateOne(ctx, bson.M{"email": req.Email}, update, &opts); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to store otp")
		return
	}

	message := "Your verification OTP is: " + otp + ". It expires in 10 minutes."

	// send using Resend (fallback to SendEmail if you prefer)
	if err := utils.SendEmailResend(req.Email, "OTP verification", message); err != nil {
		// log but still return success so UX unaffected; dev log helps
		log.Println("SendEmailResend error:", err)
	}

	utils.SendSuccess(w, "OTP sent (check email)", nil)
}

// VerifyEmail -> POST /api/setup/verify-Email-otp
// Verifies OTP for email and deletes the OTP doc on success.
func VerifyEmail1(w http.ResponseWriter, r *http.Request) {
	type reqT struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}
	var req reqT
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.OTP = strings.TrimSpace(req.OTP)
	if req.Email == "" || req.OTP == "" {
		utils.SendErr(w, http.StatusBadRequest, "email and otp required")
		return
	}

	// fetch otp doc
	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds1*time.Minute)
	defer cancel()

	var otps models.OTP
	if err := Otp.FindOne(ctx, bson.M{"email": req.Email}).Decode(&otps); err != nil {
		if err == mongo.ErrNoDocuments {
			utils.SendErr(w, http.StatusNotFound, "otp not found for this email")
			return
		}
		log.Printf("VerifyEmail: FindOne error: %v\n", err)
		utils.SendErr(w, http.StatusInternalServerError, "database error")
		return
	}

	// expiry check
	if otps.EmailOTPExpiresAt == nil || otps.EmailOTPExpiresAt.Before(time.Now()) {
		// delete stale doc
		_, _ = Otp.DeleteOne(context.Background(), bson.M{"_id": otps.ID})
		utils.SendErr(w, http.StatusBadRequest, "OTP expired")
		return
	}

	// attempt-limit check
	if otps.EmailOTPAttempts >= maxOTPAttempts1 {
		utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
		return
	}

	// verify
	ok := utils.CheckPasswordHash(req.OTP, otps.EmailOTPHash)
	if !ok {
		// increment attempts and respond
		update := bson.M{"$inc": bson.M{"emailOTPAttempts": 1}}
		opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
		var updated models.OTP
		if err := Otp.FindOneAndUpdate(context.Background(), bson.M{"email": req.Email}, update, opts).Decode(&updated); err != nil {
			log.Printf("VerifyEmail: increment attempts error: %v\n", err)
		}
		utils.SendErr(w, http.StatusUnauthorized, "invalid otp")
		return
	}

	// success -> delete OTP doc
	if _, err := Otp.DeleteOne(context.Background(), bson.M{"_id": otps.ID}); err != nil {
		log.Printf("VerifyEmail: DeleteOne error: %v\n", err)
		// not fatal for client; inform success
	}

	utils.SendSuccess(w, "email verified", nil)
}

// SendEmailOtpOwner -> POST /api/setup/send-Email-otp-owner
// Same logic as SendEmailOtp but separate endpoint (owner flow).
func SendEmailOtpOwner1(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" {
		utils.SendErr(w, http.StatusBadRequest, "email required")
		return
	}

	otp, err := utils.GenerateOTP(6)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to generate otp")
		return
	}
	log.Printf("DEV OTP for %s = %s\n", req.Email, otp)

	otpHash, err := utils.HashPassword(otp)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to secure otp")
		return
	}
	expiry := time.Now().Add(otpTTL1)

	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds1*time.Minute)
	defer cancel()

	upsert := true
	update := bson.M{
		"$set": bson.M{
			"email":             req.Email,
			"emailOTPHash":      otpHash,
			"emailOTPExpiresAt": expiry,
			"emailOTPAttempts":  0,
			"updatedAt":         time.Now(),
		},
	}
	opts := options.UpdateOptions{Upsert: &upsert}
	if _, err := Otp.UpdateOne(ctx, bson.M{"email": req.Email}, update, &opts); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to store otp")
		return
	}

	message := "Your verification OTP is: " + otp + ". It expires in 10 minutes."
	if err := utils.SendEmailResend(req.Email, "Owner OTP verification", message); err != nil {
		log.Println("SendEmailResend error:", err)
	}

	utils.SendSuccess(w, "OTP sent (check email)", nil)
}

// VerifyEmailOtpOwner -> POST /api/setup/verify-Email-otp-owner
// Verifies owner OTP and deletes the OTP doc on success.
func VerifyEmailOtpOwner(w http.ResponseWriter, r *http.Request) {
	type reqT struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}
	var req reqT
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.OTP = strings.TrimSpace(req.OTP)
	if req.Email == "" || req.OTP == "" {
		utils.SendErr(w, http.StatusBadRequest, "email and otp required")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds1*time.Minute)
	defer cancel()

	var otps models.OTP
	if err := Otp.FindOne(ctx, bson.M{"email": req.Email}).Decode(&otps); err != nil {
		if err == mongo.ErrNoDocuments {
			utils.SendErr(w, http.StatusNotFound, "otp not found for this email")
			return
		}
		utils.SendErr(w, http.StatusInternalServerError, "database error")
		return
	}

	if otps.EmailOTPExpiresAt == nil || otps.EmailOTPExpiresAt.Before(time.Now()) {
		_, _ = Otp.DeleteOne(context.Background(), bson.M{"_id": otps.ID})
		utils.SendErr(w, http.StatusBadRequest, "OTP expired")
		return
	}
	if otps.EmailOTPAttempts >= maxOTPAttempts1 {
		utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
		return
	}

	if !utils.CheckPasswordHash(req.OTP, otps.EmailOTPHash) {
		update := bson.M{"$inc": bson.M{"emailOTPAttempts": 1}}
		opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
		var updated models.OTP
		if err := Otp.FindOneAndUpdate(context.Background(), bson.M{"email": req.Email}, update, opts).Decode(&updated); err != nil {
			log.Printf("VerifyEmailOtpOwner increment attempts error: %v\n", err)
		}
		utils.SendErr(w, http.StatusUnauthorized, "invalid otp")
		return
	}

	if _, err := Otp.DeleteOne(context.Background(), bson.M{"_id": otps.ID}); err != nil {
		log.Printf("VerifyEmailOtpOwner DeleteOne error: %v\n", err)
	}

	utils.SendSuccess(w, "owner email verified", nil)
}

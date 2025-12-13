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

	"go.mongodb.org/mongo-driver/mongo/options"
)

const otpTTL = 10 * time.Minute
const maxOTPAttempts = 5
const dbCtxSeconds = 10

// ------------------
// Step A: Verify recovery contact (email/phone)
// ------------------

// SendOwnerContactOTP -> POST /setup/send-owner-contact-otp
// Body: { "email":"owner@example.com" } OR { "phone":"+911234567890" }
// Finds Owner by recoveryEmail/recoveryPhone, generates OTP and sends it.
func SendOwnerContactOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Phone string `json:"phone,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" && req.Phone == "" {
		utils.SendErr(w, http.StatusBadRequest, "email or phone required")
		return
	}


	var filter bson.M
var contactType string
if req.Email != "" {
	filter = bson.M{"recoveryEmail": req.Email}
	contactType = "email"
} else {
	filter = bson.M{"recoveryPhone": req.Phone}
	contactType = "phone"
}
	
	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds*time.Minute   )
	defer cancel()

	var owner models.Owner
	if err := Owner.FindOne(ctx, filter).Decode(&owner); err != nil {
		// In prod: don't reveal existence; but for dev we return not found
		utils.SendErr(w, http.StatusNotFound, "owner not found")
		return
	}

	now := time.Now().UTC()
// check rate limit using contact-specific fields
if contactType == "email" {
	if owner.EmailOTPExpiresAt != nil && owner.EmailOTPExpiresAt.After(now) && owner.EmailOTPAttempts >= maxOTPAttempts {
		utils.SendErr(w, http.StatusTooManyRequests, "too many attempts, try later")
		return
	}
} else {
	if owner.PhoneOTPExpiresAt != nil && owner.PhoneOTPExpiresAt.After(now) && owner.PhoneOTPAttempts >= maxOTPAttempts {
		utils.SendErr(w, http.StatusTooManyRequests, "too many attempts, try later")
		return
	}
}

	// generate OTP
	otp, err := utils.GenerateOTP(6)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to generate otp")
		return
	}

	otpHash, err := utils.HashPassword(otp)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to secure otp")
		return
	}

	expiry := time.Now().Add(otpTTL)

    update := bson.M{}
if contactType == "email" {
	update["$set"] = bson.M{
		"emailOTPHash":      otpHash,
		"emailOTPExpiresAt": expiry,
		"emailOTPAttempts":  0,
	}
} else {
	update["$set"] = bson.M{
		"phoneOTPHash":      otpHash,
		"phoneOTPExpiresAt": expiry,
		"phoneOTPAttempts":  0,
	}
}
    

	if _, err := Owner.UpdateOne(ctx, bson.M{"_id": owner.ID}, update); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to store otp")
		return
	}

	message := "Your verification OTP is: " + otp + ". It expires in 10 minutes."

	// send via the contact found — prefer the contact requested
	if req.Email != "" && owner.RecoveryEmail != "" {
		if err := utils.SendEmail(owner.RecoveryEmail, "Verify recovery email", message); err != nil {
			log.Println("SendEmail error:", err)
		}
	} else if req.Phone != "" && owner.RecoveryPhone != "" {
		if err := utils.SendSMS(owner.RecoveryPhone, message); err != nil {
			log.Println("SendSMS error:", err)
		}
	} else {
		// fallback for dev
		log.Println("DEV OTP (owner contact):", otp)
	}

	utils.SendSuccess(w, "OTP sent to recovery contact (check email or SMS)", nil)
}

// VerifyOwnerContact -> POST /setup/verify-owner-contact
// Body: { "email":"owner@example.com", "otp":"123456", "contactType":"email" }
// contactType must be "email" or "phone"

// VerifyOwnerContact -> POST /setup/verify-owner-contact
// Body: { "email":"owner@example.com", "otp":"123456", "contactType":"email" }
// contactType must be "email" or "phone"


// VerifyOwnerContact -> POST /setup/verify-owner-contact
// Body: { "email":"owner@example.com", "otp":"123456", "contactType":"email" }
// contactType must be "email" or "phone"

func VerifyOwnerContact(w http.ResponseWriter, r *http.Request) {
	type reqT struct {
		Email       string `json:"email"`
		Phone       string `json:"phone"`
		OTP         string `json:"otp"`
		ContactType string `json:"contactType"` // "email" or "phone"
	}
	var req reqT
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// normalize
	req.ContactType = strings.ToLower(strings.TrimSpace(req.ContactType))
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)
	req.OTP = strings.TrimSpace(req.OTP)

	if req.OTP == "" || (req.Email == "" && req.Phone == "") || (req.ContactType != "email" && req.ContactType != "phone") {
		utils.SendErr(w, http.StatusBadRequest, "email/phone + otp + contactType required")
		return
	}

	// build filter based on contact type
	var filter bson.M
	if req.ContactType == "email" {
		filter = bson.M{"recoveryEmail": req.Email}
	} else {
		filter = bson.M{"recoveryPhone": req.Phone}
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds*time.Minute)
	defer cancel()

	// fetch owner
	var owner models.Owner
	if err := Owner.FindOne(ctx, filter).Decode(&owner); err != nil {
		log.Printf("VerifyOwnerContact: Owner.FindOne error for filter %+v: %v\n", filter, err)
		utils.SendErr(w, http.StatusNotFound, "owner not found")
		return
	}

	// select contact-specific fields
	var hashToCheck string
	var expiresAt *time.Time
	var attempts int
	var attemptsField string

	if req.ContactType == "email" {
		hashToCheck = owner.EmailOTPHash
		expiresAt = owner.EmailOTPExpiresAt
		attempts = owner.EmailOTPAttempts
		attemptsField = "emailOTPAttempts"  
	} else {
		hashToCheck = owner.PhoneOTPHash
		expiresAt = owner.PhoneOTPExpiresAt
		attempts = owner.PhoneOTPAttempts
		attemptsField = "phoneOTPAttempts"
	}

	// basic checks
	if hashToCheck == "" || expiresAt == nil || expiresAt.Before(time.Now()) {
		utils.SendErr(w, http.StatusBadRequest, "OTP expired or not requested")
		return
	}

	// check attempt limit before verifying
	if attempts >= maxOTPAttempts {
		utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
		return
	}

	// verify OTP
	if !utils.CheckPasswordHash(req.OTP, hashToCheck) {
		// atomically increment attempts and get updated owner doc
		update := bson.M{"$inc": bson.M{attemptsField: 1}}
		opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
		var updated models.Owner
		 err := Owner.FindOneAndUpdate(ctx, bson.M{"_id": owner.ID}, update, opts).Decode(&updated); 
		if err != nil {
			// if increment failed, log but still return unauthorized
			log.Printf("VerifyOwnerContact: increment attempts error: %v\n", err)
			utils.SendErr(w, http.StatusUnauthorized, "invalid otp")
			return
		}

		// check if attempts reached limit
		var newCount int
		if attemptsField == "emailOTPAttempts" {
			newCount = updated.EmailOTPAttempts
		} else {
			newCount = updated.PhoneOTPAttempts
		}

		if newCount >= maxOTPAttempts {
			utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
			return
		}

		utils.SendErr(w, http.StatusUnauthorized, "invalid otp")
		return
	     }

	// OTP valid -> atomically set verified and clear contact-specific otp fields
	setMap := bson.M{}
	unsetMap := bson.M{}

	if req.ContactType == "email" {
		setMap["recoveryEmailVerified"] = true
		unsetMap["emailOTPHash"] = ""
		unsetMap["emailOTPExpiresAt"] = ""
		unsetMap["emailOTPAttempts"] = ""
	} else {
		setMap["recoveryPhoneVerified"] = true
		unsetMap["phoneOTPHash"] = ""
		unsetMap["phoneOTPExpiresAt"] = ""
		unsetMap["phoneOTPAttempts"] = ""
	}

	// perform update
	update := bson.M{"$set": setMap, "$unset": unsetMap}
	if _, err := Owner.UpdateOne(ctx, bson.M{"_id": owner.ID}, update); err != nil {
		log.Printf("VerifyOwnerContact: Owner.UpdateOne error: %v\n", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to mark contact verified")
		return
	}

	utils.SendSuccess(w, "contact verified", nil)
}

// ------------------
// Step B: Owner reset flow (existing handlers)
// ------------------

// RequestOwnerReset -> POST /setup/request-owner-reset
// Body: { "email": "owner@example.com" }  OR { "phone": "+911234567890" }
// Finds Owner by recovery email/phone, generates OTP, stores OTPHash and expiry, sends OTP.



func RequestOwnerReset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// normalize inputs
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)

	if req.Email == "" && req.Phone == "" {
		utils.SendErr(w, http.StatusBadRequest, "email or phone required")
		return
	}

	// build filter by recovery contact
	var filter bson.M
	var contactType string
	if req.Email != "" {
		filter = bson.M{"recoveryEmail": req.Email}
		contactType = "email"
	} else {
		filter = bson.M{"recoveryPhone": req.Phone}
		contactType = "phone"
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds*time.Minute)
	defer cancel()

	var owner models.Owner
	if err := Owner.FindOne(ctx, filter).Decode(&owner); err != nil {
		// In production, consider returning a generic message to avoid enumeration:
		// utils.SendSuccess(w, "If a recovery contact exists, an OTP was sent", nil)
		utils.SendErr(w, http.StatusNotFound, "owner not found")
		return
	}

	now := time.Now().UTC()

	// check rate limit using contact-specific fields
	if contactType == "email" {
		if owner.EmailOTPExpiresAt != nil && owner.EmailOTPExpiresAt.After(now) && owner.EmailOTPAttempts >= maxOTPAttempts {
			utils.SendErr(w, http.StatusTooManyRequests, "too many attempts, try later")
			return
		}
	} else {
		if owner.PhoneOTPExpiresAt != nil && owner.PhoneOTPExpiresAt.After(now) && owner.PhoneOTPAttempts >= maxOTPAttempts {
			utils.SendErr(w, http.StatusTooManyRequests, "too many attempts, try later")
			return
		}
	}

	// generate OTP
	otp, err := utils.GenerateOTP(6)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to generate otp")
		return
	}

	otpHash, err := utils.HashPassword(otp)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to secure otp")
		return
	}

	expiry := now.Add(otpTTL)

	// write contact-specific fields (match model names)
	update := bson.M{}
	if contactType == "email" {
		update["$set"] = bson.M{
			"emailOTPHash":      otpHash,
			"emailOTPExpiresAt": expiry,
			"emailOTPAttempts":  0,
		}
	} else {
		update["$set"] = bson.M{
			"phoneOTPHash":      otpHash,
			"phoneOTPExpiresAt": expiry,
			"phoneOTPAttempts":  0,
		}
	}

	if _, err := Owner.UpdateOne(ctx, bson.M{"_id": owner.ID}, update); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to store otp")
		return
	}

	message := "Your OTP for owner key reset is: " + otp + ". It expires in 10 minutes."

	// send using the recovery contact saved on the owner record
	if contactType == "email" && owner.RecoveryEmail != "" {
		if err := utils.SendEmail(owner.RecoveryEmail, "Owner reset OTP", message); err != nil {
			log.Println("SendEmail error:", err)
		}
	} else if contactType == "phone" && owner.RecoveryPhone != "" {
		if err := utils.SendSMS(owner.RecoveryPhone, message); err != nil {
			log.Println("SendSMS error:", err)
		}
	} else {
		// DEV fallback — log OTP for local testing only
		log.Println("DEV OTP (owner):", otp)
	}

	// In prod you may want to return a generic message here to avoid account enumeration:
	utils.SendSuccess(w, "OTP sent to recovery contact (check email or SMS)", nil)
}



// VerifyOwnerReset -> POST /setup/verify-owner-reset
// Body:
// {
//   "email":"owner@example.com",
//   "otp":"123456",
//   "newOwnerKey":"my-new-secret",
//   "createAdmin": true,
//   "admin": { "username":"name", "email":"admin@x.com", "password":"Pass123!" }
// }

func VerifyOwnerReset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email       string `json:"email"`
		Phone       string `json:"phone"`
		OTP         string `json:"otp"`
		ContactType string `json:"contactType"` // "email" or "phone"
		NewOwnerKey string `json:"newOwnerKey"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// normalize
	req.ContactType = strings.ToLower(strings.TrimSpace(req.ContactType))
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)
	req.OTP = strings.TrimSpace(req.OTP)
	req.NewOwnerKey = strings.TrimSpace(req.NewOwnerKey)

	if req.NewOwnerKey == "" || req.OTP == "" || (req.Email == "" && req.Phone == "") ||
		(req.ContactType != "email" && req.ContactType != "phone") {
		utils.SendErr(w, http.StatusBadRequest, "email/phone + otp + contactType + newOwnerKey required")
		return
	}

	// build filter
	var filter bson.M
	if req.ContactType == "email" {
		filter = bson.M{"recoveryEmail": req.Email}
	} else {
		filter = bson.M{"recoveryPhone": req.Phone}
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds*time.Minute)
	defer cancel()

	var owner models.Owner
	if err := Owner.FindOne(ctx, filter).Decode(&owner); err != nil {
		// For reset flows you may prefer a generic message to avoid enumeration,
		// but here we keep the not-found response for dev clarity.
		utils.SendErr(w, http.StatusNotFound, "owner not found")
		return
	}

	// require that the recovery contact used is already verified
	if req.ContactType == "email" && !owner.RecoveryEmailVerified {
		utils.SendErr(w, http.StatusBadRequest, "recovery email not verified")
		return
	}
	if req.ContactType == "phone" && !owner.RecoveryPhoneVerified {
		utils.SendErr(w, http.StatusBadRequest, "recovery phone not verified")
		return
	}

	// pick contact-specific otp fields
	var hashToCheck string
	var expiresAt *time.Time
	var attempts int
	var attemptsField string
	var unsetFields bson.M

	if req.ContactType == "email" {
		hashToCheck = owner.EmailOTPHash
		expiresAt = owner.EmailOTPExpiresAt
		attempts = owner.EmailOTPAttempts
		attemptsField = "emailOTPAttempts"
		unsetFields = bson.M{
			"emailOTPHash":      "",
			"emailOTPExpiresAt": "",
			"emailOTPAttempts":  "",
		}
	} else {
		hashToCheck = owner.PhoneOTPHash
		expiresAt = owner.PhoneOTPExpiresAt
		attempts = owner.PhoneOTPAttempts
		attemptsField = "phoneOTPAttempts"
		unsetFields = bson.M{
			"phoneOTPHash":      "",
			"phoneOTPExpiresAt": "",
			"phoneOTPAttempts":  "",
		}
	}

	// basic checks
	if hashToCheck == "" || expiresAt == nil || expiresAt.Before(time.Now()) {
		utils.SendErr(w, http.StatusBadRequest, "OTP expired or not requested")
		return
	}
	if attempts >= maxOTPAttempts {
		utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
		return
	}

	// verify OTP; on failure atomically increment attempts and inspect new count
	if !utils.CheckPasswordHash(req.OTP, hashToCheck) {
		update := bson.M{"$inc": bson.M{attemptsField: 1}}
		opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
		var updated models.Owner
		if err := Owner.FindOneAndUpdate(ctx, bson.M{"_id": owner.ID}, update, opts).Decode(&updated); err != nil {
			log.Printf("VerifyOwnerReset: increment %s error: %v\n", attemptsField, err)
			utils.SendErr(w, http.StatusUnauthorized, "invalid otp")
			return
		}
		// fetch new attempts count
		var newCount int
		if attemptsField == "emailOTPAttempts" {
			newCount = updated.EmailOTPAttempts
		} else {
			newCount = updated.PhoneOTPAttempts
		}
		if newCount >= maxOTPAttempts {
			utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
			return
		}
		utils.SendErr(w, http.StatusUnauthorized, "invalid otp")
		return
	}

	// OTP valid -> hash & store new owner key; clear used contact otp fields atomically
	hashedNewKey, err := utils.HashPassword(req.NewOwnerKey)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to hash new owner key")
		return
	}

	update := bson.M{
		"$set": bson.M{"hashedKey": hashedNewKey},
		"$unset": unsetFields,
	}
	if _, err := Owner.UpdateOne(ctx, bson.M{"_id": owner.ID}, update); err != nil {
		log.Printf("VerifyOwnerReset: Owner.UpdateOne error: %v\n", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to update owner key")
		return
	}

	// audit & notify
	log.Printf("Owner key rotated via recovery for owner id %v (contact type: %s)\n", owner.ID.Hex(), req.ContactType)
	if req.ContactType == "email" && owner.RecoveryEmail != "" {
		_ = utils.SendEmail(owner.RecoveryEmail, "Owner key rotated", "The owner key was successfully rotated. If this wasn't you, contact support immediately.")
	} else if req.ContactType == "phone" && owner.RecoveryPhone != "" {
		_ = utils.SendSMS(owner.RecoveryPhone, "Owner key was rotated. If this wasn't you, contact support immediately.")
	}

	utils.SendSuccess(w, "owner key reset successful", nil)
}


















































































































































































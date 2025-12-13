package controllers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)


const dbTimeoutSecond = 10

// CreateOwnerWithSecret - create or upgrade a user to admin when caller provides the OWNER_SECRET.
// Body JSON: { "username":"yourname", "email":"you@domain.com", "password":"YourPass", "ownerKey":"the-secret" }


// CreateOwnerWithSecret - create or upgrade a user to admin when caller provides the OWNER_SECRET.
// Body JSON:
// {
//   "username":"yourname",
//   "email":"you@domain.com",
//   "password":"YourPass",
//   "ownerKey":"the-secret",
//   "recoveryEmail":"recovery@domain.com",   // optional
//   "recoveryPhone":"+911234567890"         // optional
// }
func CreateOwnerWithSecret(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username      string `json:"username"`
		Email         string `json:"email"`
		Phone         string `json:"phone"`
		Password      string `json:"password"`
		OwnerKey      string `json:"ownerKey"`
		RecoveryEmail string `json:"recoveryEmail,omitempty"`
		RecoveryPhone string `json:"recoveryPhone,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Email == "" || req.Password == "" || req.OwnerKey == "" {
		utils.SendErr(w, http.StatusBadRequest, "email, password and ownerKey required")
		return
	}

	allowed := false

	// 1) Check environment OWNER_SECRET (fast path)
	envSecret := os.Getenv("OWNER_SECRET")
	if envSecret != "" && req.OwnerKey == envSecret {
		allowed = true
	} else {
		// 2) Check any stored Owner hashedKey in DB (if present)
		ctxChk, cancelChk := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancelChk()

		var ownerRec models.Owner
		// find ANY owner doc that exists, we just want to compare hashedKey(s)
		err := Owner.FindOne(ctxChk, bson.M{}).Decode(&ownerRec)
		if err == nil && ownerRec.HashedKey != "" {
			if utils.CheckPasswordHash(req.OwnerKey, ownerRec.HashedKey) {
				allowed = true
			}
		}
	}

	if !allowed {
		utils.SendErr(w, http.StatusUnauthorized, "invalid owner key")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeoutSecond*time.Minute)
    defer cancel()

	count, err := Owner.CountDocuments(ctx, bson.M{"email": req.Email})
    if err == nil && count > 0 {
       utils.SendErr(w, http.StatusConflict, "owner with this email already exists")
       return
    }


	// Hash user's password and create or update user record to role "admin"
	hashedUserPass, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	ctx, cancel = context.WithTimeout(context.Background(), dbTimeoutSecond*time.Minute)
	defer cancel()

	// Try find existing user by email
	var existingUser models.User
	err = User.FindOne(ctx, bson.M{"email": req.Email}).Decode(&existingUser)
	if err == nil {
		// update existing -> set role=admin, update password and username
		update := bson.M{"$set": bson.M{
			"username": req.Username,
			"password": hashedUserPass,
			"role":     "admin",
			"provider": "local",
			// "inviteeligible":true,
			"isactive": true,
			"joinedAt": time.Now(),
		}}
		_, err = User.UpdateOne(ctx, bson.M{"_id": existingUser.ID}, update)
		if err != nil {
			utils.SendErr(w, http.StatusInternalServerError, "failed to update user")
			return
		}
	} else {
		// create new admin user
		newUser := models.User{
			ID:       primitive.NewObjectID(),
			Username: req.Username,
			Email:    req.Email,
			Phone: req.Phone,
			Password: hashedUserPass,
			Role:     "admin",
			Provider: "local",
			JoinedAt: time.Now(),
			IsActive: true,
		}
		if _, err := User.InsertOne(ctx, newUser); err != nil {
			utils.SendErr(w, http.StatusInternalServerError, "failed to create admin user")
			return
		}
	}

	// Store a new Owner record (one per owner). Hash the ownerKey before storing.
	hashedOwnerKey, err := utils.HashPassword(req.OwnerKey)
	if err != nil {
		// user created but owner key couldn't be hashed - still return success for user creation but note the issue
		utils.SendSuccess(w, "admin created but failed to store owner key", nil)
		return
	}

	ownerRec := models.Owner{
		ID:                    primitive.NewObjectID(),
		Username:              req.Username,
		Email:                 req.Email,
		Phone:                 req.Phone,
		Role:                  "admin",
		Password:              hashedUserPass,
		HashedKey:             hashedOwnerKey,
		InviteEligible:        true,
		RecoveryEmail:         req.RecoveryEmail,
		RecoveryPhone:         req.RecoveryPhone,
		RecoveryEmailVerified: false,
		RecoveryPhoneVerified: false,
		CreatedAt:             time.Now(),
	}

	if _, err := Owner.InsertOne(ctx, ownerRec); err != nil {
		// created admin user but failed to persist owner record
		utils.SendSuccess(w, "admin created but failed to persist owner record", nil)
		return
	}


	utils.SendSuccess(w, "admin created / upgraded and owner record stored (recovery contacts saved, unverified)", nil)
}

// RotateOwnerKey - admin-only: change stored owner key (for future verification)
func RotateOwnerKey(w http.ResponseWriter, r *http.Request) {
	// ensure caller is admin
	roleCtx := r.Context().Value(middleware.RoleKey)
	if roleCtx == nil || roleCtx.(string) != "admin" {
		utils.SendErr(w, http.StatusForbidden, "admin only")
		return
	}

	var req struct {
		NewOwnerKey string `json:"newOwnerKey"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.NewOwnerKey == "" {
		utils.SendErr(w, http.StatusBadRequest, "newOwnerKey required")
		return
	}

	hk, err := utils.HashPassword(req.NewOwnerKey)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to hash key")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeoutSecond*time.Minute)
	defer cancel()

	_, err = Owner.UpdateOne(ctx, bson.M{}, bson.M{"$set": bson.M{"hashedKey": hk}})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to rotate owner key")
		return
	}
	utils.SendSuccess(w, "owner key rotated", nil)
}


// UpdateOwnerContact -> POST /setup/update-owner-contact
// Body (example):
// {
//   "currentEmail":"owner@domain.com",
//   "currentPhone":"+911234567890",
//   "ownerKey":"the-secret",
//   "updatedEmail":"newrecovery@domain.com",
//   "updatedPhone":"+911234567891"
// }
// You can pass only updatedEmail OR only updatedPhone (and the matching current contact).
func UpdateOwnerContact(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CurrentEmail string `json:"currentEmail,omitempty"`
		CurrentPhone string `json:"currentPhone,omitempty"`
		OwnerKey     string `json:"ownerKey"`
		UpdatedEmail string `json:"updatedEmail,omitempty"`
		UpdatedPhone string `json:"updatedPhone,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerKey == "" {
		utils.SendErr(w, http.StatusBadRequest, "ownerKey required")
		return
	}
	// build filter with current contact(s)
	filter := bson.M{}
	if req.CurrentEmail != "" {
		filter["email"] = req.CurrentEmail
	} else if req.CurrentPhone != "" {
		filter["recoveryPhone"] = req.CurrentPhone
	} else {
		utils.SendErr(w, http.StatusBadRequest, "currentEmail or currentPhone required")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeoutSecond*time.Minute)
	defer cancel()

	var ownerDoc models.Owner
	if err := Owner.FindOne(ctx, filter).Decode(&ownerDoc); err != nil {
		utils.SendErr(w, http.StatusNotFound, "owner not found (current contact must match)")
		return
	}

	ctx, cancel = context.WithTimeout(context.Background(), dbTimeoutSecond*time.Minute)
    defer cancel()

	
     
	var user models.User
	err:=User.FindOne(ctx, bson.M{"email":req.CurrentEmail}).Decode(&user)
	if err!=nil {
		utils.SendErr(w, http.StatusNotFound, "Owner not found" )
		return
	}

	// verify ownerKey (env OR match ownerDoc.HashedKey)
	// ok so this section is bit confusing but let's simplify it here we are comparing ownerkey with values in env file and db file to see wheather it is correct or not so first we are comparing it with env file by using this line "if !(envSecret != "" && req.OwnerKey == envSecret)" here we are saying if env file has the value of OWNER_SECRET and it matches  req.OwnerKey then ok move on otherwise run the nested if statment to check in db for this we use !(neglet symbol) this symbol say if everything is ok move on if not jump to nested if then we check nested if incase env file fails here we check if ownerDoc.HashedKey is empty or req.OwnerKey and ownerDoc.HashedKey does not match give err and if it match then ifstatment will not throw anything which means everything is ok and req.OwnerKey matched and UpdateOwnerContact func will move on
	envSecret := os.Getenv("OWNER_SECRET")
	if !(envSecret != "" && req.OwnerKey == envSecret) {
		// if not env match, check hashed stored key
		if ownerDoc.HashedKey == "" || !utils.CheckPasswordHash(req.OwnerKey, ownerDoc.HashedKey) {
			utils.SendErr(w, http.StatusUnauthorized, "invalid ownerKey")
			return
		}
	}
      
// see this case is same like filter:=bson.M{} from above but above why we used else if and not here above we used 
// else to print err but here we used different condition " if len(update)==0" why the simple answer is above we 
// are finding the record, we only want one identifier (either email or phone) therefore else if will work but 
// here we want both email and number to update if here we used elseif then even if we provide both email and 
// number only email will get updated due to else if and insted of this condition "if len(update)==0" we simply 
// used else This else would only pair with the last if (the if req.UpdatedPhone != ""). not with first if there 
// we used different condition here
	// Build update: change recoveryEmail/Phone and mark verified=false (owner must re-verify)
	setMap := bson.M{}
	if req.UpdatedEmail != "" {
		setMap["recoveryEmail"] = req.UpdatedEmail
		setMap["email"] = req.UpdatedEmail
		setMap["recoveryEmailVerified"] = false
	}
	if req.UpdatedPhone != "" {
		setMap["recoveryPhone"] = req.UpdatedPhone
		setMap["phone"] = req.UpdatedPhone
		setMap["recoveryPhoneVerified"] = false
	}
	if len(setMap) == 0 {
		utils.SendErr(w, http.StatusBadRequest, "nothing to update")
		return
	}

	_, err = Owner.UpdateOne(ctx, bson.M{"_id": ownerDoc.ID}, bson.M{"$set": setMap})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to update owner contact")
		return
	}  
    
	 update:= bson.M{"$set":bson.M{"email":req.UpdatedEmail}}

	 _, err = User.UpdateOne(ctx, bson.M{"_id": user.ID},update)
	 if err != nil {
		 utils.SendErr(w, http.StatusInternalServerError, "failed to update owner contact in user collection")
		 return
	 }
	utils.SendSuccess(w, "owner contact updated; please re-verify new contact(s)", nil)
    }

	


// DeleteAdminByOwner -> POST /setup/delete-admin
// Body:
// {
//   "targetEmail":"someone@example.com",
//   "ownerKey":"the-secret"
// }
func DeleteAdminByOwner(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetEmail string `json:"targetEmail"`
		OwnerKey    string `json:"ownerKey"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.TargetEmail == "" || req.OwnerKey == "" {
		utils.SendErr(w, http.StatusBadRequest, "targetEmail and ownerKey required")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeoutSecond*time.Minute)
	defer cancel()

	// verify ownerKey exists (either env OWNER_SECRET or any Owner hashedKey)
	envSecret := os.Getenv("OWNER_SECRET")
	authorized := false
	if envSecret != "" && req.OwnerKey == envSecret {
		authorized = true
	} else {
		// try to find any Owner record whose hashedKey matches provided ownerKey
		var o models.Owner
		err := Owner.FindOne(ctx, bson.M{}).Decode(&o)
		if err == nil && o.HashedKey != "" && utils.CheckPasswordHash(req.OwnerKey, o.HashedKey) {
			authorized = true
		}
	}
	if !authorized {
		utils.SendErr(w, http.StatusUnauthorized, "invalid owner key")
		return
	}

	// delete the user (admin) document
	res, err := User.DeleteOne(ctx, bson.M{"email": req.TargetEmail})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to delete admin")
		return
	}
	if res.DeletedCount == 0 {
		utils.SendErr(w, http.StatusNotFound, "user not found")
		return
	}

	utils.SendSuccess(w, "admin user deleted", nil)
}


// ok so why cant this part of DeleteAdminByOwner
//  envSecret := os.Getenv("OWNER_SECRET") 
//  authorized := false 
//  if envSecret != "" && req.OwnerKey == envSecret { 
//   authorized = true 
// } else { 
//    var o models.Owner err := Owner.FindOne(ctx, bson.M{}).Decode(&o)
	// if err == nil && o.HashedKey != "" && utils.CheckPasswordHash(req.OwnerKey, o.HashedKey) {
	// authorized = true
	// } }
	// if !authorized { 
	// utils.SendErr(w, http.StatusUnauthorized, "invalid owner key")
	// return 
	// } 
	// can not be written like this 
	// envsecretekey := os.Getenv("OWNER_SECRET") 
	// if !(envsecretekey!="" && req.OwnerKey==envsecretekey) { 
	// if owner.HashedKey=="" || !utils.CheckPasswordHash(req.OwnerKey, owner.HashedKey){
		// utils.SendErr(w, http.StatusBadRequest, "ownerkey is invalid") 
		// return } }
	// of UpdateOwnerContact
// 

// In UpdateOwnerContact
// 
// // Before you check the DB key, you already have an owner object loaded from the DB (because you fetched the record earlier with FindOne to validate the current contact).
// 
// In DeleteAdminByOwner
// 
// At this point in the function, you haven’t queried the DB yet. You don’t have an owner object to compare against.
// 
// UpdateOwnerContact → you already fetched the owner, so you can reuse it.
// 
// DeleteAdminByOwner → you haven’t fetched any owner yet, so you must explicitly query for one.

func OwnerLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	// Decode request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		utils.SendErr(w, http.StatusBadRequest, "email and password required")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	var owner models.Owner
	err := Owner.FindOne(ctx, bson.M{"email": req.Email}).Decode(&owner)
	if err != nil {
		utils.SendErr(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	// Check password
	if !utils.CheckPasswordHash(req.Password, owner.Password) {
		utils.SendErr(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	// Generate JWT using your existing util
	token, err := utils.GenerateToken(owner.ID.Hex(), "owner")
	if err != nil {
		log.Println("Token generation error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	// Return success response
	utils.SendSuccess(w, "login successful", map[string]interface{}{
		"token": token,
		"owner": bson.M{
			"id":       owner.ID.Hex(),
			"username": owner.Username,
			"email":    owner.Email,
			"role":     "owner",
		},
	})
}

func VerifyEmailotp(w http.ResponseWriter, r *http.Request) {
	type reqT struct {
		Email       string `json:"email"`
		// Phone       string `json:"phone"`
		OTP         string `json:"otp"`
		//ContactType string `json:"contactType"` // "email" or "phone"
	}
	var req reqT
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// normalize
	// req.ContactType = strings.ToLower(strings.TrimSpace(req.ContactType))
	// req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	// req.Phone = strings.TrimSpace(req.Phone)
	req.OTP = strings.TrimSpace(req.OTP)

	if req.OTP == "" {
		utils.SendErr(w, http.StatusBadRequest, " otp Required")
		return
	}

	// build filter based on contact type
	// var filter bson.M
	// if req.Email != "" {
		// filter = bson.M{"email": req.Email}
	// }
	// before: ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds*time.Second)



// --- replace existing FindOne + verify block with this ---
req.Email = strings.ToLower(strings.TrimSpace(req.Email))

// Try read (with a short retry for transient DB hiccups)
var otpss models.OTP
var findErr error
for attempt := 1; attempt <= 2; attempt++ {
    ctxTry, cancelTry := context.WithTimeout(context.Background(), 10*time.Minute)
    findErr = Otp.FindOne(ctxTry, bson.M{"email": req.Email}).Decode(&otpss)
    cancelTry()
    if findErr == nil {
        break
    }
    log.Printf("VerifyEmailotp: FindOne attempt %d error: %v\n", attempt, findErr)
    time.Sleep(200 * time.Millisecond)
}
if findErr != nil {
    if findErr == mongo.ErrNoDocuments {
        utils.SendErr(w, http.StatusNotFound, "otp not found for this email")
        return
    }
    log.Printf("VerifyEmailotp: final FindOne error: %v\n", findErr)
    utils.SendErr(w, http.StatusInternalServerError, "database error (try again)")
    return
}

// Log helpful info (DO NOT log the hash itself in prod)
log.Printf("VerifyEmailotp: email=%s attempts=%d expiresAt=%v\n", otpss.Email, otpss.EmailOTPAttempts, otpss.EmailOTPExpiresAt)

// 1) expiry check
if otpss.EmailOTPExpiresAt == nil || otpss.EmailOTPExpiresAt.Before(time.Now()) {
    utils.SendErr(w, http.StatusBadRequest, "OTP expired")
    return
}

// 2) attempt-limit check
if otpss.EmailOTPAttempts >= 50 {
    utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
    return
}

// 3) verify OTP
ok := utils.CheckPasswordHash(req.OTP, otpss.EmailOTPHash)
log.Printf("VerifyEmailotp: email=%s otp_entered=%s check_ok=%v\n", req.Email, req.OTP, ok)
if !ok {
    // increment attempts and return unauthorized
    update := bson.M{"$inc": bson.M{"emailOTPAttempts": 1}}
    opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
    var updated models.OTP
    if err := Otp.FindOneAndUpdate(context.Background(), bson.M{"email": req.Email}, update, opts).Decode(&updated); err != nil {
        log.Printf("VerifyEmailotp: increment attempts error: %v\n", err)
    } else {
        log.Printf("VerifyEmailotp: attempts incremented: %d\n", updated.EmailOTPAttempts)
    }
    utils.SendErr(w, http.StatusUnauthorized, "invalid otp")
    return
}

// success -> clear otp fields and respond
unsetMap := bson.M{
    "emailOTPHash":      "",
    "emailOTPExpiresAt": "",
    "emailOTPAttempts":  "",
}
if _, err := Otp.UpdateOne(context.Background(), bson.M{"_id": otpss.ID}, bson.M{"$unset": unsetMap}); err != nil {
    log.Printf("VerifyEmailotp: clear otp error: %v\n", err)
    utils.SendErr(w, http.StatusInternalServerError, "failed to mark verified")
    return
}
utils.SendSuccess(w, "email verified", nil)

}

func SendEmailOtpOwner(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		// Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == ""  {
		utils.SendErr(w, http.StatusBadRequest, "email required")
		return
	}

	otp, err := utils.GenerateOTP(6)
    if err != nil {
	    utils.SendErr(w, http.StatusInternalServerError, "failed to generate otp")
	    return
    }
	// after otp generated
   log.Printf("DEV OTP for %s = %s\n", req.Email, otp)

    otpHash, err := utils.HashPassword(otp)
    if err != nil {
	    utils.SendErr(w, http.StatusInternalServerError, "failed to secure otp")
	    return
    }
    expiry := time.Now().Add(10*time.Minute)
	 var otps models.OTP
//  var contactType string
    req.Email = strings.ToLower(strings.TrimSpace(req.Email))
    otps.Email = req.Email

    otps.EmailOTPHash = otpHash
    otps.EmailOTPExpiresAt = &expiry
	otps.EmailOTPAttempts=0


	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds*time.Minute)
	defer cancel()


	if _,err := Otp.InsertOne(ctx,&otps); err != nil {
		// In prod: don't reveal existence; but for dev we return not found
		utils.SendErr(w, http.StatusNotFound, "unable to insert")
		return
	}

	now := time.Now().UTC()
// check rate limit using contact-specific fields

	if otps.EmailOTPExpiresAt != nil && otps.EmailOTPExpiresAt.After(now) && otps.EmailOTPAttempts >= 10 {
		utils.SendErr(w, http.StatusTooManyRequests, "too many attempts, try later")
		return
	}
	// generate OTP
    // update := bson.M{}
 
	// update["$set"] = bson.M{
		// "emailOTPHash":      otpHash,
		// "emailOTPExpiresAt": expiry,
		// "emailOTPAttempts":  0,
	// }

	// if _, err := User.UpdateOne(ctx, bson.M{"email": req.Email}, update); err != nil {
		// utils.SendErr(w, http.StatusInternalServerError, "failed to store otp")
		// return
	// }

	message := "Your verification OTP is: " + otp + ". It expires in 10 minutes."

	// send via the contact found — prefer the contact requested
	if req.Email != ""  {
		if err := utils.SendEmail(otps.Email, "Verify recovery email", message); err != nil {
			log.Println("SendEmail error:", err)
		}
	} else {
		// fallback for dev
		log.Println("DEV OTP (owner contact):", otp)
	}

	utils.SendSuccess(w, "OTP sent (check email)", nil)
}
package controllers

import (
	"animecommunityproject/middleware"
	models "animecommunityproject/models"
	// "fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"animecommunityproject/utils"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// useridCtx := r.Context().Value(middleware.UserIDKey)
// r.Context().Value(key) returns an interface{} type.
// interface{} in Go can hold any type (string, int, struct, etc.).
// So useridCtx is not yet a string, it’s just a generic container.

// userid := useridCtx.(string)
// This is called type assertion.
// It tells Go: “I know useridCtx actually contains a string, so treat it as a string.”
// Without this, you cannot use it as a string in Go (e.g., pass to MongoDB functions or string operations).
const dbTimeoutSeconds = 10
func RegisterUser(w http.ResponseWriter, r *http.Request) {
    var user models.User

	err:=  json.NewDecoder(r.Body).Decode(&user)
	if err!=nil{
		utils.SendErr(w, http.StatusBadRequest, "Unable to Decode")
		return
	}

	utils.ToLowerStructStrings(&user)

     inviteToken := r.URL.Query().Get("inviteToken") 

	// If invite provided, atomically consume it and set role
	if inviteToken != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		inv, err := consumeInvite(ctx, inviteToken)
		if err != nil {
			utils.SendErr(w, http.StatusBadRequest, "Invalid or expired invite token")
			return
		}
		// assign role from invite
		user.Role = inv.Role
		user.InviteEligible = inv.InviteEligible
	}

	
    // Hash password (only for local provider)

	if user.Provider=="" || user.Provider=="local"{
		hashedpass, err:= utils.HashPassword(user.Password)
		if err!=nil{
			utils.SendErr(w,http.StatusUnauthorized, "unable to hashed password")
			return
		}
		user.Password = hashedpass
		user.Provider = "local"
	}
	user.JoinedAt= time.Now()
	user.IsActive = true

	// Handle role
	if user.Role==""{
		user.Role="fan"
	}else if user.Role=="creator"{
        user.Role="pending_creator"
	}
    // Insert into DB
	_,err  = User.InsertOne(context.Background(), user)
	if err!=nil{
		utils.SendErr(w, http.StatusInternalServerError, "Unable Register User")
		return
	}
	utils.SendSuccess(w, "User Registered successfully", nil)
}

func LoginUser(w http.ResponseWriter, r *http.Request)  {
	var req struct{
		Email string `json:"email"`
		Password string `json:"password"`
    }

	err:= json.NewDecoder(r.Body).Decode(&req)
	if err!=nil{
		utils.SendErr(w, http.StatusBadRequest, "unable to find request body")
		return
	}
	utils.ToLowerStructStrings(&req)
    var user models.User

	ctx, cancle := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancle()

	err = User.FindOne(ctx, bson.M{"email":req.Email}).Decode(&user)
	if err!=nil{
		utils.SendErr(w, http.StatusInternalServerError, "Invalid Email or Password")
		return
	}
    
	if user.Provider != "local"{
		utils.SendErr(w, http.StatusUnauthorized, "Please Login With Google")
		return
	}

	hashed := utils.CheckPasswordHash(req.Password, user.Password )
	if !hashed{
       utils.SendErr(w, http.StatusUnauthorized, "Invalid Email or Password")
	   return
	}

token, err := utils.GenerateToken(user.ID.Hex(), user.Role)
if err != nil {
    log.Println("GenerateToken error:", err) // <-- crucial debug line
    utils.SendErr(w, http.StatusInternalServerError, "Failed to generate token")
    return
}


// secureFlag := false
	// if os.Getenv("ENV") == "production" {
		// secureFlag = true
	// }
	// http.SetCookie(w, &http.Cookie{
		// Name:     "access_token",
		// Value:    token,
		// Path:     "/",
		// Expires:  time.Now().Add(24 * time.Hour),
		// HttpOnly: true,
		// Secure:   secureFlag,
		// SameSite: http.SameSiteLaxMode,
	// })
	utils.SendSuccess(w, "Login Successfully", map[string]interface{}{
		"token":token,
		"user": map[string]interface{}{
			"id": user.ID.Hex(),
			"name": user.Username,
			"email":user.Email,
			"role":user.Role,
		},
	})

}

func GetUserProfile(w http.ResponseWriter, r *http.Request)  {
	
	uidCtx := r.Context().Value(middleware.UserIDKey)
roleCtx := r.Context().Value(middleware.RoleKey)
if uidCtx == nil || roleCtx == nil {
    utils.SendErr(w, http.StatusBadRequest, "Empty Context")
    return
}
userid, ok := uidCtx.(string)
role, ok2 := roleCtx.(string)
if !ok || !ok2 {
    utils.SendErr(w, http.StatusBadRequest, "Invalid context types")
    return
}
	requestid := r.URL.Query().Get("id")
	if role =="admin" || requestid != ""{
    objId, err := primitive.ObjectIDFromHex(requestid)
	if err!=nil {
		utils.SendErr(w, http.StatusBadRequest, "Invalid user id")
		return
	}
	  var user models.User

	 err =  User.FindOne(context.Background(), bson.M{"_id": objId}).Decode(&user)
	 if err!=nil{
		if err == mongo.ErrNoDocuments{
            utils.SendErr(w, http.StatusNotFound, "Database Err")
			return
		}
		utils.SendErr(w, http.StatusNotFound, "User Not Found")
		return
	 }
	 utils.SendSuccess(w, "ok", user)
	 return
	}

	loginid,err:=primitive.ObjectIDFromHex(userid)
	if err!=nil{
		utils.SendErr(w, http.StatusBadRequest, "Invalid Use Id")
		}
    var user models.User
	err = User.FindOne(context.Background(), bson.M{"_id":loginid}).Decode(&user)
	if err!=nil{
		if err==mongo.ErrNoDocuments{
	    utils.SendErr(w, http.StatusInternalServerError, "Database err")
		return
	}	
	utils.SendErr(w, http.StatusInternalServerError, "user not found")
	return
	}
	utils.SendSuccess(w, "ok", user)
	
}

func UpdateMyProfile(w http.ResponseWriter, r *http.Request)  {
	useridctx := r.Context().Value(middleware.UserIDKey)
	if useridctx == ""{
		utils.SendErr(w, http.StatusBadRequest, "Empty Context")
		return
	}
	userid:= useridctx.(string)
	ObjId, err:=primitive.ObjectIDFromHex(userid)
	if err!=nil{
		utils.SendErr(w, http.StatusBadRequest, "Invalid User Id")
		return
	}

	var updatedata map[string]interface{}
	err = json.NewDecoder(r.Body).Decode(&updatedata)
	if err!=nil{
		utils.SendErr(w, http.StatusUnauthorized, "Invalid request body")
		return
	}

	delete(updatedata, "role")
	delete(updatedata, "email")
	delete(updatedata, "provider")
	delete(updatedata, "_id")
	
	update := bson.M{"$set": updatedata}
	ctx, cancel := context.WithTimeout(r.Context(), dbTimeoutSeconds*time.Minute)
	defer cancel()
	_, err = User.UpdateOne(ctx, bson.M{"_id":ObjId}, update)
	if err!=nil{
		utils.SendErr(w, http.StatusNotFound, "Database err")
		return
	}
	utils.SendSuccess(w, "ok", nil)
}

func UpdateUserByAdmin(w http.ResponseWriter, r *http.Request, userId string)  {
    roleCtx := r.Context().Value(middleware.RoleKey)
    if roleCtx == nil || roleCtx.(string) != "admin" {
        utils.SendErr(w, http.StatusForbidden, "Only admin can update users")
        return
    }
	
	ObjId, err:=primitive.ObjectIDFromHex(userId)
	if err!= nil{
		utils.SendErr(w, http.StatusInternalServerError, "Invalid User Id")
		return
	}

	var updatedata map[string]interface{}
	err =json.NewDecoder(r.Body).Decode(&updatedata)
	if err!=nil{
		utils.SendErr(w, http.StatusUnauthorized, "Invalid Request Body")
		return
	}

	delete(updatedata, "_id")
	
    update := bson.M{"$set": updatedata}
	ctx, cancel := context.WithTimeout(r.Context(), dbTimeoutSeconds*time.Minute)
	defer cancel()
	_, err = User.UpdateOne(ctx, bson.M{"_id":ObjId}, update)
	if err!=nil{
		if err==mongo.ErrNoDocuments{
		utils.SendErr(w, http.StatusInternalServerError, "Database Err")
		return
		}
		utils.SendErr(w, http.StatusUnauthorized, "user not found")
	}
	utils.SendSuccess(w, "ok", nil)
}

func DeleteMyAccount(w http.ResponseWriter , r *http.Request)  {
	Useridctx := r.Context().Value(middleware.UserIDKey)
	if Useridctx==""{
		utils.SendErr(w, http.StatusBadRequest, "Empty Context")
		return
	}

	userId, ok := Useridctx.(string)
	if !ok || userId == "" {
		utils.SendErr(w, http.StatusUnauthorized, "Invalid auth context")
		return
	}

	userid , err :=primitive.ObjectIDFromHex(userId)
	if err!=nil{
		utils.SendErr(w, http.StatusUnauthorized, "Invalid User Id")
		return
	}
	update := bson.M{"$set": bson.M{"isactive":false}}
	ctx, cancel := context.WithTimeout(r.Context(), dbTimeoutSeconds*time.Minute)
	defer cancel()
	_, err = User.UpdateOne(ctx, bson.M{"_id": userid},update)
	if err!=nil{
		utils.SendErr(w, http.StatusUnauthorized, "Database err")
		return
	}
	utils.SendSuccess(w, "Accout Deactivated", nil)
}

func DeleteUserByAdmin(w http.ResponseWriter, r *http.Request , userId string)  {
	roleCtx := r.Context().Value(middleware.RoleKey)
    if roleCtx == nil || roleCtx.(string) != "admin" {
        utils.SendErr(w, http.StatusForbidden, "Only admin can delete users")
        return
    }
	
	ObjId, err:= primitive.ObjectIDFromHex(userId)
	if err!=nil{
		utils.SendErr(w, http.StatusUnauthorized, "Invalid User Id")
		return
	}

	update:= bson.M{"$set": bson.M{"isactive":false}}
	ctx, cancel := context.WithTimeout(r.Context(), dbTimeoutSeconds*time.Minute)
	defer cancel()
	_, err = User.UpdateOne(ctx, bson.M{"_id":ObjId},update)
	if err!=nil{
		if err==mongo.ErrNoDocuments{
			utils.SendErr(w, http.StatusNotFound, "user not found")
			return
		}
		utils.SendErr(w, http.StatusBadRequest, "DataBase Err")
		return
	}
	utils.SendSuccess(w, "Deleted Siuccessfully", nil)
}

func GetAllUsers(w http.ResponseWriter, r *http.Request)  {
	ctx, cancel := context.WithTimeout(r.Context(), dbTimeoutSeconds*time.Minute)
	defer cancel()
	cur, err:= User.Find(ctx,bson.M{})
	if err!=nil{
		utils.SendErr(w, http.StatusInternalServerError, "Databse err")
		return
	}
	defer cur.Close(ctx)

	var users []models.User
	// cur.All(...) tells MongoDB driver:
    // “Read all results from cursor and put them inside users slice”.
	err = cur.All(ctx, &users)
	if err!=nil{
		utils.SendErr(w, http.StatusBadRequest, "failed to fetch data")
		return
	}
	utils.SendSuccess(w, "Data Fetched sucessfully", users)
}

func ApproveCreator(w http.ResponseWriter, r *http.Request, userId string)  {
	roleCtx := r.Context().Value(middleware.RoleKey)
    if roleCtx == nil || roleCtx.(string) != "admin" {
        utils.SendErr(w, http.StatusForbidden, "Only admin can approve creators")
        return
    }
	
	ObjId, err := primitive.ObjectIDFromHex(userId)
	if err!=nil{
		utils.SendErr(w, http.StatusUnauthorized, "Invalid User Id")
		return
	}
    
	update:= bson.M{"$set":bson.M{"role":"creator"}}
	ctx, cancel := context.WithTimeout(r.Context(), dbTimeoutSeconds*time.Minute)
	defer cancel()
	_, err = User.UpdateOne(ctx, bson.M{"_id":ObjId}, update)
	if err!=nil{
		utils.SendErr(w, http.StatusInternalServerError, "Database err")
		return
	}
	utils.SendSuccess(w, "Creator Approved", nil)
}


func SendEmailOtp(w http.ResponseWriter, r *http.Request) {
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
	 var user models.User
//  var contactType string
    req.Email = strings.ToLower(strings.TrimSpace(req.Email))
    user.Email = req.Email

    user.EmailOTPHash = otpHash
    user.EmailOTPExpiresAt = &expiry
	user.EmailOTPAttempts=0


	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds*time.Minute)
	defer cancel()


	if _,err := Otp.InsertOne(ctx,&user); err != nil {
		// In prod: don't reveal existence; but for dev we return not found
		utils.SendErr(w, http.StatusNotFound, "unable to insert")
		return
	}

	now := time.Now().UTC()
// check rate limit using contact-specific fields

	if user.EmailOTPExpiresAt != nil && user.EmailOTPExpiresAt.After(now) && user.EmailOTPAttempts >= 10 {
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
		if err := utils.SendEmail(user.Email, "Verify recovery email", message); err != nil {
			log.Println("SendEmail error:", err)
		}
	} else {
		// fallback for dev
		log.Println("DEV OTP (owner contact):", otp)
	}

	utils.SendSuccess(w, "OTP sent (check email)", nil)
}

func VerifyEmail(w http.ResponseWriter, r *http.Request) {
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
	var filter bson.M
	if req.Email != "" {
		filter = bson.M{"email": req.Email}
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), dbCtxSeconds*time.Minute)
	defer cancel()

	// fetch owner
	var user models.User
	if err := Otp.FindOne(ctx, filter).Decode(&user); err != nil {
		log.Printf("VerifyOwnerContact: Owner.FindOne error for filter %+v: %v\n", filter, err)
		utils.SendErr(w, http.StatusNotFound, "user not found")
		return
	}

	// select contact-specific fields
	// var hashToCheck string
	// var expiresAt *time.Time
	// var attempts int
	

		// hashToCheck = user.EmailOTPHash
		// expiresAt = user.EmailOTPExpiresAt
		// attempts = user.EmailOTPAttempts
		
	 //else {
		// hashToCheck = owner.PhoneOTPHash
		// expiresAt = owner.PhoneOTPExpiresAt
		// attempts = owner.PhoneOTPAtte
		// 3+mpts
		// attemptsField = "phoneOTPAttempts"
	//}

	// basic checks
	// if user.EmailOTPHash == "" || user.EmailOTPExpiresAt == nil || user.EmailOTPExpiresAt.Before(time.Now()) {
		// utils.SendErr(w, http.StatusBadRequest, "OTP expired or not requested")
		// return
	// }
     
	var attemptsField string
    attemptsField = "emailOTPAttempts"  
	// check attempt limit before verifying
	if user.EmailOTPAttempts >= 50 {
		utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
		return
	}

	// verify OTP
	if !utils.CheckPasswordHash(req.OTP, user.EmailOTPHash) {
		// atomically increment attempts and get updated owner doc
		update := bson.M{"$inc": bson.M{attemptsField: 1}}
		opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
		var updated models.User
		 err := Otp.FindOneAndUpdate(ctx, bson.M{"email": req.Email}, update, opts).Decode(&updated); 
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
		} 
		
		if newCount >= maxOTPAttempts {
			utils.SendErr(w, http.StatusTooManyRequests, "too many wrong attempts")
			return
		}

		utils.SendErr(w, http.StatusUnauthorized, "invalid otp")
		return
	     }

	// OTP valid -> atomically set verified and clear contact-specific otp fields
	// setMap := bson.M{}
	unsetMap := bson.M{}

	if req.Email != "" {
		// setMap["recoveryEmailVerified"] = true
		unsetMap["emailOTPHash"] = ""
		unsetMap["emailOTPExpiresAt"] = ""
		unsetMap["emailOTPAttempts"] = ""
	 }// else {
		// setMap["recoveryPhoneVerified"] = true
		// unsetMap["phoneOTPHash"] = ""
		// unsetMap["phoneOTPExpiresAt"] = ""
		// unsetMap["phoneOTPAttempts"] = ""
	// }

	// perform update
	update := bson.M{ "$unset": unsetMap}
	if _, err := Otp.UpdateOne(ctx, bson.M{"_id": user.ID}, update); err != nil {
		log.Printf("VerifyOwnerContact: Owner.UpdateOne error: %v\n", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to mark contact verified")
		return
	}

	utils.SendSuccess(w, "email verified", nil)
}
func UploadAvatar(w http.ResponseWriter, r *http.Request) {
	// Ensure user
	userHex, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userHex == "" {
		utils.SendErr(w, http.StatusUnauthorized, "auth required")
		return
	}
	userOID, err := primitive.ObjectIDFromHex(userHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid user id")
		return
	}

	// Parse multipart form (max 10MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid form data")
		return
	}

	file, header, err := r.FormFile("avatar")
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "avatar file required")
		return
	}
	defer file.Close()

	// Generate a unique temp filename
	ext := strings.ToLower(filepath.Ext(header.Filename))
	tempName := primitive.NewObjectID().Hex() + ext
	tempPath := filepath.Join(os.TempDir(), tempName)

	// Save file temporarily
	dst, err := os.Create(tempPath)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to save file")
		return
	}
	_, err = io.Copy(dst, file)
	dst.Close()
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to write file")
		return
	}

	// Upload to Cloudinary
	cloudURL, err := utils.UploadToCloudinary(tempPath)
	if err != nil {
		log.Println("Cloudinary upload error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to upload avatar")
		return
	}

	// Update user record
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"avatar":     cloudURL,
			"updated_at": time.Now(),
		},
	}

	if _, err := User.UpdateOne(ctx, bson.M{"_id": userOID}, update); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to update user")
		return
	}

	utils.SendSuccess(w, "avatar uploaded", map[string]interface{}{
		"avatar": cloudURL,
	})
}

// PATCH /api/users/me/avatar
func UpdateMyAvatar(w http.ResponseWriter, r *http.Request) {
	uid := r.Context().Value(middleware.UserIDKey)
	if uid == nil {
		utils.SendErr(w, http.StatusUnauthorized, "auth required")
		return
	}

	userID, err := primitive.ObjectIDFromHex(uid.(string))
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var body struct {
		Avatar string `json:"avatar"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid json body")
		return
	}

	body.Avatar = strings.TrimSpace(body.Avatar)

	if body.Avatar == "" {
		utils.SendErr(w, http.StatusBadRequest, "avatar url required")
		return
	}

	// Do NOT lowercase avatar URL — URLs and paths can be case-sensitive
	update := bson.M{
		"$set": bson.M{
			"avatar":     body.Avatar,
			"updated_at": time.Now(),
		},
	}

	if _, err := User.UpdateByID(r.Context(), userID, update); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to update avatar")
		return
	}

	utils.SendSuccess(w, "updated", nil)
}
// func UpgradeUser(w http.ResponseWriter, r *http.Request) {
    // uid := r.Context().Value(middleware.UserIDKey)
    // if uid == nil {
        // utils.SendErr(w, http.StatusUnauthorized, "auth required")
        // return
    // }
    // userID, _ := primitive.ObjectIDFromHex(uid.(string))
// 
    // var req struct {
        // Plan string `json:"plan"` // monthly | quarterly | yearly
    // }
    // if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        // utils.SendErr(w, http.StatusBadRequest, "invalid payload")
        // return
    // }
// 
    // var duration time.Duration
    // switch strings.ToLower(req.Plan) {
    // case "yearly":
        // duration = 365 * 24 * time.Hour
    // case "quarterly":
        // duration = 90 * 24 * time.Hour
    // default: // monthly
        // duration = 30 * 24 * time.Hour
    // }
// 
    // now := time.Now()
    // expiry := now.Add(duration)
// 
    // update := bson.M{
        // "$set": bson.M{
            // "is_pro":      true,
            // "pro_expires": expiry,
        // },
    // }
// 
    // ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
    // defer cancel()
// 
    // if _, err := User.UpdateByID(ctx, userID, update); err != nil {
        // utils.SendErr(w, http.StatusInternalServerError, "failed to upgrade")
        // return
    // }
// 
    // utils.SendSuccess(w, "upgraded", bson.M{
        // "is_pro":      true,
        // "pro_expires": expiry,
    // })
// }

// UpgradeUser upgrades a user to a premium plan
func UpgradeUser(w http.ResponseWriter, r *http.Request) {
    userIDctx := r.Context().Value(middleware.UserIDKey)
    if userIDctx == nil {
        utils.SendErr(w, http.StatusUnauthorized, "unauthorized")
        return
    }

    userIDHex, ok := userIDctx.(string)
    if !ok || userIDHex == "" {
        utils.SendErr(w, http.StatusBadRequest, "invalid user id")
        return
    }

    userObjID, err := primitive.ObjectIDFromHex(userIDHex)
    if err != nil {
        utils.SendErr(w, http.StatusBadRequest, "invalid user id format")
        return
    }

    var body struct {
        Plan          string `json:"plan"`
        PaymentLinkID string `json:"payment_link_id"`
        PaymentID     string `json:"payment_id"`
    }

    if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
        utils.SendErr(w, http.StatusBadRequest, "invalid request")
        return
    }

    plan := strings.ToLower(strings.TrimSpace(body.Plan))
    if plan != "yearly" && plan != "monthly" {
        plan = "monthly"
    }

    expiry := time.Now().UTC()
    if plan == "yearly" {
        expiry = expiry.AddDate(1, 0, 0)
    } else {
        expiry = expiry.AddDate(0, 1, 0)
    }

    ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
    defer cancel()

    update := bson.M{
        "$set": bson.M{
            "plan":         plan,
            "plan_expiry":  expiry,
            "is_pro":       true,
            "pro_expires":  expiry,
            "updated_at":   time.Now(),
        },
    }

    _, err = User.UpdateOne(ctx, bson.M{"_id": userObjID}, update)
    if err != nil {
        utils.SendErr(w, http.StatusInternalServerError, "failed to update user")
        return
    }

    // Fetch updated user
    var updated models.User
    if err := User.FindOne(ctx, bson.M{"_id": userObjID}).Decode(&updated); err != nil {
        utils.SendErr(w, http.StatusInternalServerError, "failed to fetch updated user")
        return
    }

    utils.SendSuccess(w, "plan upgraded", map[string]any{
        "user": updated,
    })
}




















































































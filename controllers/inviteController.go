package controllers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const inviteTTLDefaultHours = 72
var ErrInviteInvalid = errors.New("invite invalid/used/expired")

// helper to generate secure token
func genToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CreateInvite - POST /api/admin/invite
// body: { "role":"project_manager", "expiresHours":48, "inviteEligible": false }
func CreateInvite(w http.ResponseWriter, r *http.Request) {
	// auth + role check
	userIDctx := r.Context().Value(middleware.UserIDKey)
	if userIDctx == nil {
		utils.SendErr(w, http.StatusUnauthorized, "missing auth")
		return
	}
	currentUserID := userIDctx.(string)
	roleCtx := r.Context().Value(middleware.RoleKey)
	callerRole := ""
	if roleCtx != nil {
		callerRole, _ = roleCtx.(string)
	}

	// only admin or project_manager can create invites
	if callerRole != "admin" && callerRole != "project_manager" {
		utils.SendErr(w, http.StatusForbidden, "only admin or project_manager can create invites")
		return
	}

	// parse body
	var req struct {
		Role          string `json:"role"`
		ExpiresHours  int    `json:"expiresHours"`
		InviteEligible bool  `json:"inviteEligible,omitempty"` // whether this invite should create an invite-eligible admin
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Role = strings.TrimSpace(strings.ToLower(req.Role))
	if req.Role == "" {
		utils.SendErr(w, http.StatusBadRequest, "role required")
		return
	}

	// permission rule: only admin can create admin invites
	if req.Role == "admin" && callerRole != "admin" {
		utils.SendErr(w, http.StatusForbidden, "only admin can create admin invites")
		return
	}

	// If caller requests inviteEligible=true, ensure the caller is allowed to create such invites.
	// We check the caller's User record inviteEligible flag.
	ctxCheck, cancelCheck := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancelCheck()
	var callerUser models.User
	canSetInviteEligible := false
	oid, err:=primitive.ObjectIDFromHex(currentUserID)
	if err!=nil{
		utils.SendErr(w, http.StatusBadRequest, "failed to convert id")
	}
	 err = User.FindOne(ctxCheck, bson.M{"_id":oid}).Decode(&callerUser); 
	if err == nil {
		if callerUser.InviteEligible {
			canSetInviteEligible = true
		}
	}
	// optionally also check Owner record if you set InviteEligible on Owner (try to find by email from callerUser)
	if !canSetInviteEligible && callerUser.Email != "" {
		var ownerRec models.Owner
		 err := Owner.FindOne(ctxCheck, bson.M{"email": callerUser.Email}).Decode(&ownerRec); 
		if err == nil {
			if ownerRec.InviteEligible {
				canSetInviteEligible = true
			}
		}
	}

	if req.InviteEligible && !canSetInviteEligible {
		utils.SendErr(w, http.StatusForbidden, "you are not allowed to create invite-eligible invites")
		return
	}

	// expiry
	hours := req.ExpiresHours
	if hours <= 0 {
		hours = inviteTTLDefaultHours
	}
	expiresAt := time.Now().Add(time.Duration(hours) * time.Hour)

	// generate token
	token, err := genToken(16)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	invite := models.Invite{
		Token:         token,
		Role:          req.Role,
		CreatedBy:     currentUserID,
		InviteEligible: req.InviteEligible,
		Used:          false,
		ExpiresAt:     expiresAt,
		CreatedAt:     time.Now(),
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	if _, err := Invite.InsertOne(ctx, invite); err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to save invite")
		return
	}

	utils.SendSuccess(w, "invite created", map[string]interface{}{
		"token":         token,
		"role":          req.Role,
		"inviteEligible": req.InviteEligible,
		"expires_at":    expiresAt,
	})
}

// here in this function we took context and token as parameter because In Go + MongoDB, every database call needs a context. Context is like a timer/cancel signal → if the DB takes too long, or request is cancelled, it stops. and took token string because The function needs the invite token from the user to look up the invite in the DB.
// and this token is coming from registeruser func basically this func is designed to mark token as used, bacially createinvite func is generating the token and that token is beign used while doing registration of new user as admin so while registring we are sending this toke in request body registeruser func is extrcting the token form quey param (or request body) and passing it in the consumeInvite func there and here the consume invite func is accepting the context and token send by register user func to find the document in the invite collection and to upadte it as used=true

// now why we returning *models.Invite because the caller (registeuser) needs details like role , inviteEligible means while registring user using invitelink registeruser fucn need to know what should be value of role , inviteEligible and other things therefore we are returning *models.invite (The pointer (*) is used so we don’t copy the whole struct unnecessarily, just return a reference ).
func consumeInvite(ctx context.Context, token string) (*models.Invite, error) {
	now := time.Now()
	filter := bson.M{
		"token":     token,
		"used":      false,
		"expiresAt": bson.M{"$gt": now},
	}
	update := bson.M{
		"$set": bson.M{
			"used":   true,
			"usedAt": now,
		},
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var inv models.Invite
	err := Invite.FindOneAndUpdate(ctx, filter, update, opts).Decode(&inv)
	if err != nil {
		// if err == mongo.ErrNoDocuments -> invite not valid
		return nil, ErrInviteInvalid
	}

	// ✅ Now the Invite struct already has InviteEligible field
	// Because we included it when saving in CreateInvite,
	// decoding automatically fills it into `inv.InviteEligible`.

	return &inv, nil
}

// func primitiveObjectIDFromHexOrZero(hexid string) primitive.ObjectID {
	// oid, err := primitive.ObjectIDFromHex(hexid)
	// if err != nil {
		// return primitive.NilObjectID
	// }
	// return oid
// }
// 
package controllers

import (
	"animecommunityproject/models"
	"animecommunityproject/utils"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/api/idtoken"
)

// r.GET("/auth/google/callback", GoogleCallbackHandler)

// GoogleSignupLogin handles both signup & login with Google
func GoogleSignupLogin(w http.ResponseWriter, r *http.Request) {
	// 1. Parse request body
	var req struct {
		IDToken string `json:"id_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "Invalid Input")
		return
	}

	// 2. Verify Google ID token
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	if clientID == "" {
		utils.SendErr(w, http.StatusInternalServerError, "Missing GOOGLE_CLIENT_ID in env")
		return
	}

	payload, err := idtoken.Validate(context.Background(), req.IDToken, clientID)
	if err != nil {
		 log.Println("❌ Google token validate error:", err)
		utils.SendErr(w, http.StatusUnauthorized, "Invalid Google Token")
		return
	}

	// 3. Extract info from payload
	email, _ := payload.Claims["email"].(string)
	name, _ := payload.Claims["name"].(string)

	if email == "" {
		utils.SendErr(w, http.StatusBadRequest, "Email not found in Google token")
		return
	}

	// 4. Find or create user in DB
	var user models.User
	err = User.FindOne(context.Background(), bson.M{"email": email}).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			// User not found → create new
			newUser := models.User{
				ID:       primitive.NewObjectID(),
				Username: name,
				Email:    email,
				Password: "",            // Google users don’t have password
				Role:     "fan",         // default role
				Provider: "google",      // mark as Google provider
				JoinedAt: time.Now(),
			}

			_, insertErr := User.InsertOne(context.Background(), newUser)
			if insertErr != nil {
				utils.SendErr(w, http.StatusInternalServerError, "Failed to create user")
				return
			}
			user = newUser
		} else {
			utils.SendErr(w, http.StatusInternalServerError, "Database Error")
			return
		}
	} else {
		// If user exists but is local → reject
		if user.Provider != "google" {
			utils.SendErr(w, http.StatusUnauthorized, "Please login with Email & Password")
			return
		}
	}

	// 5. Generate JWT
	token, err := utils.GenerateToken(user.ID.Hex(), user.Role)
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	// 6. Send success response
	utils.SendSuccess(w, "Google login successful", map[string]interface{}{
		"token": token,
		"user": map[string]interface{}{
			"id":    user.ID.Hex(),
			"name":  user.Username,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

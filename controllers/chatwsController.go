package controllers

// import (
// 	"animecommunityproject/models"
// 	"animecommunityproject/utils"
// 	"context"
// 	"log"
// 	"net/http"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/golang-jwt/jwt/v5"
// 	"github.com/gorilla/mux"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // replace your CommunityWSHandler with this
// func CommunityWSHandler(w http.ResponseWriter, r *http.Request) {
// 	// --- Token extraction (robust) ---
// 	tokenStr := strings.TrimSpace(r.URL.Query().Get("token"))

// 	// If token looks like "Bearer <token>" in query, handle that
// 	if strings.HasPrefix(strings.ToLower(tokenStr), "bearer ") {
// 		parts := strings.Fields(tokenStr)
// 		if len(parts) >= 2 {
// 			tokenStr = parts[1]
// 		}
// 	}

// 	// fallback to Authorization header
// 	if tokenStr == "" {
// 		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
// 		if authHeader != "" {
// 			parts := strings.Fields(authHeader)
// 			if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
// 				tokenStr = parts[1]
// 			}
// 		}
// 	}

// 	// debug log: show where token came from and length
// 	log.Println("CommunityWSHandler: token present?", tokenStr != "", " tokenLen=", len(tokenStr), " rawQuery=", r.URL.RawQuery)

// 	if tokenStr == "" {
// 		utils.SendErr(w, http.StatusUnauthorized, "token missing")
// 		return
// 	}

// 	secret := os.Getenv("SECRETE_KEY")
// 	if secret == "" {
// 		log.Println("CommunityWSHandler: missing SECRETE_KEY env")
// 		utils.SendErr(w, http.StatusInternalServerError, "server misconfigured")
// 		return
// 	}

// 	claims := jwt.MapClaims{}
// 	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
// 		// ensure signing method is HMAC
// 		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, jwt.ErrTokenSignatureInvalid
// 		}
// 		return []byte(secret), nil
// 	})
// 	if err != nil {
// 		// log error for debugging
// 		log.Println("CommunityWSHandler: jwt.ParseWithClaims error:", err)
// 		utils.SendErr(w, http.StatusUnauthorized, "invalid or expired token")
// 		return
// 	}
// 	if !token.Valid {
// 		log.Println("CommunityWSHandler: token is not valid")
// 		utils.SendErr(w, http.StatusUnauthorized, "invalid token")
// 		return
// 	}

// 	userHex, _ := claims["user_id"].(string)
// 	role, _ := claims["role"].(string)
// 	log.Println("CommunityWSHandler: token OK user_id=", userHex, " role=", role)

// 	userOID, err := primitive.ObjectIDFromHex(userHex)
// 	if err != nil {
// 		utils.SendErr(w, http.StatusBadRequest, "invalid user id")
// 		return
// 	}

// 	// community id path param -> room
// 	vars := mux.Vars(r)
// 	commID := vars["id"]
// 	if commID == "" {
// 		utils.SendErr(w, http.StatusBadRequest, "community id required")
// 		return
// 	}
// 	commOID, err := primitive.ObjectIDFromHex(commID)
// 	if err != nil {
// 		utils.SendErr(w, http.StatusBadRequest, "invalid community id")
// 		return
// 	}

// 	// Validate membership if community private
// 	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
// 	defer cancel()
// 	ok, err := IsUserMemberOfCommunity(ctx, userOID, commOID)
// 	if err != nil {
// 		log.Println("CommunityWSHandler: membership check failed:", err)
// 		utils.SendErr(w, http.StatusInternalServerError, "membership check failed")
// 		return
// 	}
// 	if !ok {
// 		utils.SendErr(w, http.StatusForbidden, "must join community to chat")
// 		return
// 	}

// 	// Upgrade websocket
// 	conn, err := upgrader.Upgrade(w, r, nil)
// 	if err != nil {
// 		log.Println("CommunityWSHandler: ws upgrade err:", err)
// 		return
// 	}

// 	if Hub == nil {
// 		InitChatHub()
// 	}

// 	room := Hub.GetOrCreateRoom(commOID)

// 	client := &Client{
// 		conn:     conn,
// 		userID:   userOID,
// 		room:     room,
// 		send:     make(chan *models.ChatMessage, 128),
// 		closeSig: make(chan struct{}),
// 	}

// 	// register
// 	room.register <- client

// 	// start pumps
// 	go client.writePump()
// 	go client.readPump()
// }

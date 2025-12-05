package middleware

import (
	"context"

	"net/http"
	"os"
	"strings"

	"animecommunityproject/utils"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	RoleKey   contextKey = "role"
)

// ✅ Normal Authenticate — used for REST routes
func Authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		secret := os.Getenv("SECRETE_KEY")
		if secret == "" {
			utils.SendErr(w, http.StatusInternalServerError, "missing secret key")
			return
		}

		tokenStr := ""
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			parts := strings.Fields(authHeader)
			if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
				tokenStr = parts[1]
			}
		}
		if tokenStr == "" {
			if c, err := r.Cookie("access_token"); err == nil && c.Value != "" {
				tokenStr = c.Value
			}
		}
		if tokenStr == "" {
			tokenStr = r.URL.Query().Get("token")
		}

		if tokenStr == "" {
			utils.SendErr(w, http.StatusUnauthorized, "token missing")
			return
		}

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			utils.SendErr(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		userID, _ := claims["user_id"].(string)
		role, _ := claims["role"].(string)

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		ctx = context.WithValue(ctx, RoleKey, role)
		next(w, r.WithContext(ctx))
	}
}

// ✅ Special lightweight version for WebSocket connections

// add import "log" at top of file

// func AuthenticateWS(next http.HandlerFunc) http.HandlerFunc {
    // return func(w http.ResponseWriter, r *http.Request) {
        // secret := os.Getenv("SECRETE_KEY")
        // if secret == "" {
            // log.Println("AuthenticateWS: SECRETE_KEY MISSING")
            // http.Error(w, "server misconfigured", http.StatusInternalServerError)
            // return
        // }
// 
        // tokenStr := r.URL.Query().Get("token")
        // if tokenStr == "" {
            // authHeader := r.Header.Get("Authorization")
            // parts := strings.Fields(authHeader)
            // if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
                // tokenStr = parts[1]
            // }
        // }
// 
        // if tokenStr == "" {
            // log.Println("AuthenticateWS: token missing")
            // http.Error(w, "token missing", http.StatusUnauthorized)
            // return
        // }
// 
        // log.Println("AuthenticateWS: got token length=", len(tokenStr))
// 
        // claims := jwt.MapClaims{}
        // token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
            // return []byte(secret), nil
        // })
        // if err != nil || !token.Valid {
            // log.Println("AuthenticateWS: token parse error:", err)
            // http.Error(w, "invalid token", http.StatusUnauthorized)
            // return
        // }
// 
        // userID, _ := claims["user_id"].(string)
        // role, _ := claims["role"].(string)
        // log.Println("AuthenticateWS: token ok; user_id=", userID, " role=", role)
// 
        // ctx := context.WithValue(r.Context(), UserIDKey, userID)
        // ctx = context.WithValue(ctx, RoleKey, role)
        // next(w, r.WithContext(ctx))
    // }
// }
// 
// 
// 
// 
// 
// 
// 
// 
// 
// 
// 
// 
// 
























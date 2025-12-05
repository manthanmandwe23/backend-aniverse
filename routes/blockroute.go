package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"

	"github.com/gorilla/mux"
)

func BlockRoutes(r *mux.Router) {
	r.HandleFunc("/api/users/{_id}/block",   middleware.Authenticate(controllers.BlockUser)).Methods("POST")
	r.HandleFunc("/api/users/{_id}/unblock", middleware.Authenticate(controllers.UnblockUser)).Methods("POST")
	r.HandleFunc("/api/users/me/blocks",    middleware.Authenticate(controllers.ListMyBlockedUsers)).Methods("GET")
}

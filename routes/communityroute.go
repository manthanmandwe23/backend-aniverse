package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"

	"github.com/gorilla/mux"
)

func CommunityRoutes(r *mux.Router) {
	// ---------- PUBLIC ----------
	// list communities (search, tag, pagination)
	r.HandleFunc("/api/communities", controllers.GetAllCommunities).Methods("GET")

	// (optional) if you later add GetCommunityByID in controllers:
	// r.HandleFunc("/api/communities/{id}", controllers.GetCommunityByID).Methods("GET")

	// ---------- AUTHENTICATED (member actions) ----------
	r.HandleFunc(
		"/api/communities/{id}/join",
		middleware.Authenticate(controllers.JoinCommunity),
	).Methods("PATCH")

	r.HandleFunc(
		"/api/communities/{id}/leave",
		middleware.Authenticate(controllers.LeaveCommunity),
	).Methods("PATCH")

	// ---------- ADMIN ----------
	r.HandleFunc(
		"/api/admin/communities",
		middleware.Authenticate(middleware.CheckRole("admin")(controllers.CreateCommunity)),
	).Methods("POST")

	r.HandleFunc(
		"/api/admin/communities/{id}",
		middleware.Authenticate(middleware.CheckRole("admin")(controllers.UpdateCommunity)),
	).Methods("PATCH")

	r.HandleFunc(
		"/api/admin/communities/{id}",
		middleware.Authenticate(middleware.CheckRole("admin")(controllers.DeleteCommunity)),
	).Methods("DELETE")
}
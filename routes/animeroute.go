package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"

	"github.com/gorilla/mux"
)

func AnimeRoutes(r *mux.Router) {
	// Public
	r.HandleFunc("/api/anime", controllers.GetAllAnime).Methods("GET")
	r.HandleFunc("/api/anime/{id}", controllers.GetAnimeByID).Methods("GET")
	r.HandleFunc("/api/anime/featured", controllers.GetFeaturedAnime).Methods("GET")

	// Admin (protected)
	r.HandleFunc("/api/admin/anime",
		middleware.Authenticate(middleware.CheckRole("admin")(controllers.CreateAnime)),
	).Methods("POST")

	r.HandleFunc("/api/admin/anime/{id}",
		middleware.Authenticate(middleware.CheckRole("admin")(controllers.UpdateAnime)),
	).Methods("PATCH")

	r.HandleFunc("/api/admin/anime/{id}",
		middleware.Authenticate(middleware.CheckRole("admin")(controllers.DeleteAnime)),
	).Methods("DELETE")

	r.HandleFunc("/api/admin/anime/{id}/feature",
		middleware.Authenticate(middleware.CheckRole("admin")(controllers.ToggleFeaturedAnime)),
	).Methods("PATCH")
}

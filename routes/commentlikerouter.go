package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"

	"github.com/gorilla/mux"
)

func CommentLikeRoutes(r *mux.Router) {
	// Comments
	r.HandleFunc("/api/posts/{id}/comments", controllers.ListComments).Methods("GET")
	r.HandleFunc("/api/posts/{id}/comments", middleware.Authenticate(controllers.CreateComment)).Methods("POST")
	r.HandleFunc("/api/comments/{id}", middleware.Authenticate(controllers.UpdateComment)).Methods("PATCH")
	r.HandleFunc("/api/comments/{id}", middleware.Authenticate(controllers.DeleteComment)).Methods("DELETE")

	// Likes (toggle)
	r.HandleFunc("/api/posts/{id}/like", middleware.Authenticate(controllers.ToggleLikePost)).Methods("POST")
	r.HandleFunc("/api/comments/{id}/like", middleware.Authenticate(controllers.ToggleLikeComment)).Methods("POST")
}

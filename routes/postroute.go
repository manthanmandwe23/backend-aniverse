// routes/posts.go
package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"

	"github.com/gorilla/mux"
)

func PostRoutes(r *mux.Router) {
	// Public
	r.HandleFunc("/api/posts", controllers.GetPosts).Methods("GET")
    r.HandleFunc("/api/posts/{_id}", middleware.Authenticate(controllers.GetPostByID)).Methods("GET")

	// Authenticated
	r.HandleFunc("/api/posts", middleware.Authenticate(controllers.CreatePost)).Methods("POST")
	r.HandleFunc("/api/posts/update/{_id}", middleware.Authenticate(controllers.UpdatePost)).Methods("PATCH")
	r.HandleFunc("/api/posts/delete/{_id}", middleware.Authenticate(controllers.DeletePost)).Methods("DELETE")

	// Admin actions (pin/feature/lock)
	r.HandleFunc("/api/admin/posts/{_id}/pin", middleware.Authenticate(middleware.CheckRole("admin")(controllers.TogglePin))).Methods("POST")
	r.HandleFunc("/api/admin/posts/{_id}/feature", middleware.Authenticate(middleware.CheckRole("admin")(controllers.ToggleFeature))).Methods("POST")
	r.HandleFunc("/api/admin/posts/{_id}/lock", middleware.Authenticate(middleware.CheckRole("admin")(controllers.ToggleLock))).Methods("POST")
}

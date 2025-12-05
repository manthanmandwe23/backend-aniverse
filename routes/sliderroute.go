package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"

	"github.com/gorilla/mux"
)

func SliderRoutes(r *mux.Router) {
	// Public read
	r.HandleFunc("/api/home/slider", controllers.GetHomeSlider).Methods("GET")

	// Admin (create/toggle/delete)
	r.HandleFunc("/api/admin/slider", middleware.Authenticate(middleware.CheckRole("admin")(controllers.CreateSliderItem))).Methods("POST")
	r.HandleFunc("/api/admin/slider/{id}/feature", middleware.Authenticate(middleware.CheckRole("admin")(controllers.ToggleFeaturedSlider))).Methods("PATCH")
	r.HandleFunc("/api/admin/slider/{id}", middleware.Authenticate(middleware.CheckRole("admin")(controllers.DeleteSliderItem))).Methods("DELETE")
}

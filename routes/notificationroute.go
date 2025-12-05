package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"
	"github.com/gorilla/mux"
)

func NotificationRoutes(r *mux.Router) {
	r.HandleFunc("/api/notifications", middleware.Authenticate(controllers.GetMyNotifications)).Methods("GET")
	r.HandleFunc("/api/notifications/{id}/read", middleware.Authenticate(controllers.MarkNotificationRead)).Methods("PATCH")
	r.HandleFunc("/api/notifications/{id}", middleware.Authenticate(controllers.DeleteNotification)).Methods("DELETE")

	// admin broadcast
	r.HandleFunc("/api/admin/notifications", middleware.Authenticate(middleware.CheckRole("admin")(controllers.BroadcastSystemNotification))).Methods("POST")
}

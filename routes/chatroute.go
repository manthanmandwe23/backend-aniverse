package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"
	"github.com/gorilla/mux"
)

func ChatRoutes(r *mux.Router) {
	// WS /ws/community?community_id=<id>&token=<jwt>
	r.HandleFunc("/ws/community", middleware.AuthenticateWS(controllers.CommunityWS))
}






package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"

	"github.com/gorilla/mux"
)

func PollRoutes(r *mux.Router) {
	r.HandleFunc("/api/polls", middleware.Authenticate(middleware.CheckRole("admin", "creator")(controllers.CreatePoll))).Methods("POST")
	r.HandleFunc("/api/polls", controllers.GetPolls).Methods("GET")
	r.HandleFunc("/api/polls/{id}", controllers.GetPollByID).Methods("GET")
	r.HandleFunc("/api/polls/{id}/vote", middleware.Authenticate(controllers.VoteOnPoll)).Methods("POST")
	r.HandleFunc("/api/polls/{id}", middleware.Authenticate(middleware.CheckRole("admin")(controllers.DeletePoll))).Methods("DELETE")
}

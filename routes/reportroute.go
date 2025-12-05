package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"
	"github.com/gorilla/mux"
) 

func ReportRoutes(r *mux.Router) {
	// user
	r.HandleFunc("/api/reports", middleware.Authenticate(controllers.CreateReport)).Methods("POST")

	// admin
	r.HandleFunc("/api/admin/reports", middleware.Authenticate(middleware.CheckRole("admin")(controllers.GetAllReports))).Methods("GET")
	r.HandleFunc("/api/admin/reports/{id}", middleware.Authenticate(middleware.CheckRole("admin")(controllers.UpdateReportStatus))).Methods("PATCH")
}

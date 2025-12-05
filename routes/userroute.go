package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"
	"net/http"

	"github.com/gorilla/mux"
)

// UserRoutes registers user-related routes.
func UserRoutes(r *mux.Router) {
	// ============ PUBLIC ROUTES ============
	r.HandleFunc("/api/users/register", controllers.RegisterUser).Methods("POST")
	r.HandleFunc("/api/users/login", controllers.LoginUser).Methods("POST")
	r.HandleFunc("/api/users/google", controllers.GoogleSignupLogin).Methods("POST")

	// ============ PROTECTED ROUTES ============
	r.HandleFunc("/api/users/me", middleware.Authenticate(controllers.GetUserProfile)).Methods("GET")
	r.HandleFunc("/api/users/me", middleware.Authenticate(controllers.UpdateMyProfile)).Methods("PATCH")
	r.HandleFunc("/api/users/me", middleware.Authenticate(controllers.DeleteMyAccount)).Methods("DELETE")

	// ============ ADMIN ROUTES ============
	// We wrap each admin route individually with Authenticate+CheckRole("admin")
	// because CheckRole is implemented as func(http.HandlerFunc)http.HandlerFunc.
	r.HandleFunc("/api/admin/users", middleware.Authenticate(middleware.CheckRole("admin")(controllers.GetAllUsers))).Methods("GET")

	r.HandleFunc("/api/admin/users/{id}", middleware.Authenticate(middleware.CheckRole("admin")(func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		controllers.UpdateUserByAdmin(w, r, vars["id"])
	}))).Methods("PATCH")

	r.HandleFunc("/api/admin/users/{id}", middleware.Authenticate(middleware.CheckRole("admin")(func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		controllers.DeleteUserByAdmin(w, r, vars["id"])
	}))).Methods("DELETE")

	r.HandleFunc("/api/admin/users/{id}/approve", middleware.Authenticate(middleware.CheckRole("admin")(func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		controllers.ApproveCreator(w, r, vars["id"])
	}))).Methods("PATCH")


		// Block / Unblock (path param style)
	// Example: PATCH /api/users/{id}/block
	// r.HandleFunc("/api/users/{id}/block", middleware.Authenticate(controllers.BlockUser)).Methods("PATCH")
	// r.HandleFunc("/api/users/{id}/unblock", middleware.Authenticate(controllers.UnblockUser)).Methods("PATCH")
    

	// Block / Unblock

	 r.HandleFunc("/api/setup/send-Email-otp", controllers.SendEmailOtp).Methods("POST")
     r.HandleFunc("/api/setup/verify-Email-otp", controllers.VerifyEmail).Methods("POST")

	 // add to routes registration, e.g. in main.go or AnimeRoutes:
r.HandleFunc("/api/home/slider", controllers.GetHomeSlider).Methods("GET")
// r.HandleFunc("/api/users/me/avatar", middleware.Authenticate(controllers.UploadAvatar)).Methods("POST")
// in routes/user routes function (UserRoutes)
r.HandleFunc("/api/users/me/avatar", middleware.Authenticate(controllers.UploadAvatar)).Methods("POST")

r.HandleFunc("/api/users/me/avatar", middleware.Authenticate(controllers.UpdateMyAvatar)).Methods("PATCH")

r.HandleFunc("/api/users/upgrade", middleware.Authenticate(controllers.UpgradeUser)).Methods("PATCH")



	}
package routes

import (
	"animecommunityproject/controllers"
	"animecommunityproject/middleware"

	"github.com/gorilla/mux"
)

func OwnerRoute(r *mux.Router) {
	// public
	r.HandleFunc("/api/setup/create-owner", controllers.CreateOwnerWithSecret).Methods("POST")
	r.HandleFunc("/api/users/register", controllers.RegisterUser).Methods("POST")
	r.HandleFunc("/api/users/login", controllers.LoginUser).Methods("POST")
	r.HandleFunc("/api/setup/owner-login", controllers.OwnerLogin).Methods("POST")


	// admin routes
	r.HandleFunc("/api/admin/invite", middleware.Authenticate(controllers.CreateInvite)).Methods("POST")
	// rotate owner key (admin-only)
	r.HandleFunc("/api/setup/rotate-owner-key", middleware.Authenticate(controllers.RotateOwnerKey)).Methods("POST")

    r.HandleFunc("/api/setup/send-owner-contact-otp", controllers.SendOwnerContactOTP).Methods("POST")
    r.HandleFunc("/api/setup/verify-owner-contact", controllers.VerifyOwnerContact).Methods("POST")

    r.HandleFunc("/api/setup/request-owner-reset", controllers.RequestOwnerReset).Methods("POST")
    r.HandleFunc("/api/setup/verify-owner-reset", controllers.VerifyOwnerReset).Methods("POST")

	r.HandleFunc("/api/setup/update-owner-contact", controllers.UpdateOwnerContact).Methods("POST")
    r.HandleFunc("/api/setup/delete-admin", controllers.DeleteAdminByOwner).Methods("POST")

	r.HandleFunc("/api/setup/send-Email-otp-owner", controllers.SendEmailOtpOwner).Methods("POST")
r.HandleFunc("/api/setup/verify-Email-otp-owner", controllers.VerifyEmailotp).Methods("POST")
}

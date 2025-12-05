package routes

import (
	"animecommunityproject/controllers"

	"github.com/gorilla/mux"
)

func EmailOtpRoutes(r *mux.Router) {
	// user signup OTP
	r.HandleFunc("/api/getup/send-Email-otp", controllers.SendEmailOtp1).Methods("POST")
	r.HandleFunc("/api/getup/verify-Email-otp", controllers.VerifyEmail1).Methods("POST")

	// owner OTP (separate endpoints)
	r.HandleFunc("/api/getup/send-Email-otp-owner", controllers.SendEmailOtpOwner1).Methods("POST")
	r.HandleFunc("/api/getup/verify-Email-otp-owner", controllers.VerifyEmailOtpOwner).Methods("POST")
}

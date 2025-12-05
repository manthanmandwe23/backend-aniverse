package routes

import (
	"animecommunityproject/controllers"
	// "animecommunityproject/middleware"
	"github.com/gorilla/mux"
)

func PaymentRoutes(r *mux.Router) {
	


r.HandleFunc("/api/payments/razorpay/create-link", controllers.CreatePaymentLink).Methods("POST")
r.HandleFunc("/api/payments/qr", controllers.ServePaymentQR).Methods("GET") // query ?url=
r.HandleFunc("/api/payments/razorpay/link/{link_id}/poll", controllers.PollLinkPayments).Methods("GET")

// api.razorpay.com/v1/payment_links/{link_id}/payments
// 
	// api/payments/razorpay/payment_links/{link_id}/poll
	
}

// {"amount":199,"currency":"INR","description":"Donate","customer":{"name":"sajal","email":"sajal@example.com"}}


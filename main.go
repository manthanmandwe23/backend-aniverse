package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"animecommunityproject/config"
	"animecommunityproject/controllers"
	"animecommunityproject/routes"
	"animecommunityproject/utils"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

// 🧭 Middleware to log every request coming in
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("→ %s %s from %s\n", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

// 🌐 CORS middleware – allows frontend (Netlify) to call backend
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: after you know your Netlify URL, replace "*" with that URL.
		// Example: "https://gentle-banoffee-739471.netlify.app"
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {

	wd, _ := os.Getwd()
fmt.Println("WORKING DIR:", wd)

	// 1️⃣ Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using system env variables")
	}
	log.Println("Razorpay key loaded:", os.Getenv("RAZORPAY_KEY_ID"))
	log.Println("SECRETE_KEY present?:", os.Getenv("SECRETE_KEY") != "")

	if err := utils.InitCloudinary(); err != nil {
    log.Fatal("Cloudinary init failed:", err)
}


	// 2️⃣ Connect to MongoDB
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		log.Fatal("❌ MONGO_URI not set in .env or environment")
	}
	if err := config.InitClient(mongoURI); err != nil {
		log.Fatal("❌ DB connection failed:", err)
	}

	// 3️⃣ Initialize collections
	if err := controllers.InitCollections(); err != nil {
		log.Fatal("❌ InitCollections failed:", err)
	}

	// Initialize community indexes
	{
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := controllers.InitCommunityIndexes(ctx); err != nil {
			log.Fatal("❌ InitCommunityIndexes failed:", err)
		}
	}

	controllers.InitChatHub()

	// 4️⃣ Setup router
	r := mux.NewRouter()

	// 🧩 Register routes
	routes.UserRoutes(r)
	routes.OwnerRoute(r)
	routes.AnimeRoutes(r)
	routes.PostRoutes(r)
	routes.BlockRoutes(r)
	routes.CommentLikeRoutes(r)
	routes.PollRoutes(r)
	routes.CommunityRoutes(r)
	routes.NotificationRoutes(r)
	routes.ReportRoutes(r)
	routes.PaymentRoutes(r)
	routes.SliderRoutes(r)
	routes.ChatRoutes(r)
	routes.EmailOtpRoutes(r)

	// Static files
	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("✅ Server is running"))
	}).Methods("GET")

	// 🧠 Print all registered routes for debugging
	if err := r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		path, _ := route.GetPathTemplate()
		methods, _ := route.GetMethods()
		log.Printf("Registered route: %s %v\n", path, methods)
		return nil
	}); err != nil {
		log.Println("route walk error:", err)
	}

	// Apply middlewares: logger, then CORS
	loggedRouter := requestLogger(r)
	finalHandler := cors(loggedRouter)

	// 5️⃣ Start background worker
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		controllers.StartPollExpiryWorker(ctx)
	}()

	// 6️⃣ Start HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:    ":" + port,
		Handler: finalHandler,
	}

	go func() {
		fmt.Println("🚀 Server running on port", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server error: %v", err)
		}
	}()

	// 7️⃣ Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("⚠️ Shutdown signal received...")

	cancel()
	wg.Wait()
	log.Println("✅ Background workers stopped")

	log.Println("✅ App shutdown complete")
}

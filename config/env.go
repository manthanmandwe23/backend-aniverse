// config/env.go
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	// Load .env file only in development (not needed in production if env already set)
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️  Warning: .env file not found, relying on system environment variables")
	}

	requiredVars := []string{"MONGO_URI", "SECRETE_KEY", "BCRYPT_PEPPER", "GOOGLE_CLIENT_ID"}
	for _, v := range requiredVars {
		if os.Getenv(v) == "" {
			log.Fatalf("❌ Missing required environment variable: %s", v)
		}
	}
}

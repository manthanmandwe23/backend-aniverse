package config

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

// InitClient connects to MongoDB and assigns Client.
// mongoURI should come from env.
func InitClient(mongoURI string) error {
	if mongoURI == "" {
		return errors.New("MONGO_URI is empty")
	}

	clientOptions := options.Client().ApplyURI(mongoURI)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("mongodb not connected: %w", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("mongodb ping error: %w", err)
	}

	Client = client
	fmt.Println("✅ MongoDB connected successfully")
	return nil
}

package controllers

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// InitCommunityIndexes ensures all important indexes exist and fixes missing slugs if needed.
func InitCommunityIndexes(ctx context.Context) error {
	fmt.Println("⚙️  Creating indexes for Community and Messages collections...")

	// --- STEP 1: Backfill missing slugs (for existing communities) ---
	cur, err := Community.Find(ctx, bson.M{"$or": []bson.M{
		{"slug": bson.M{"$exists": false}},
		{"slug": ""},
		{"slug": nil},
	}})
	if err == nil {
		defer cur.Close(ctx)
		for cur.Next(ctx) {
			var c struct {
				ID   any    `bson:"_id"`
				Name string `bson:"name"`
			}
			if err := cur.Decode(&c); err == nil {
				slug := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(c.Name), " ", "-"))
				if slug == "" {
					slug = fmt.Sprintf("community-%v", time.Now().UnixNano())
				}
				_, _ = Community.UpdateByID(ctx, c.ID, bson.M{"$set": bson.M{"slug": slug}})
				log.Printf("↻ Backfilled slug for community '%s' → %s\n", c.Name, slug)
			}
		}
	}

	// --- STEP 2: Create community indexes ---
	_, err = Community.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().
				SetUnique(true).
				SetSparse(true). // prevents duplicate slug=null crash
				SetName("slug_unique_idx"),
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
			Options: options.Index().SetName("created_at_desc_idx"),
		},
		{
			Keys: bson.D{{Key: "tags", Value: 1}},
			Options: options.Index().SetName("tags_idx"),
		},
		{
			Keys: bson.D{{Key: "members", Value: 1}},
			Options: options.Index().SetName("members_idx"),
		},
	})
	if err != nil {
		return fmt.Errorf("❌ failed to create community indexes: %w", err)
	}

	// --- STEP 3: Create message indexes ---
	_, err = Messages.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "community_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("community_messages_idx"),
		},
		{
			Keys: bson.D{
				{Key: "sender_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("sender_messages_idx"),
		},
	})
	if err != nil {
		return fmt.Errorf("❌ failed to create message indexes: %w", err)
	}

	fmt.Println("✅ Community and Message indexes ready.")
	return nil
}

package controllers

// import (
// 	"context"
// 	"log"
// 	"os"
// 	"time"

// 	redis "github.com/redis/go-redis/v9"
// )

// var RedisClient *redis.Client

// // InitRedis tries to connect to Redis if REDIS_ADDR is set.
// // If REDIS_ADDR is empty the app will continue to run without Redis (single-instance mode).
// func InitRedis() error {
// 	addr := os.Getenv("REDIS_ADDR")
// 	if addr == "" {
// 		log.Println("InitRedis: REDIS_ADDR not set — continuing without Redis (single-instance chat only)")
// 		return nil
// 	}

// 	opt := &redis.Options{
// 		Addr:     addr,
// 		Password: os.Getenv("REDIS_PASSWORD"),
// 		DB:       0,
// 	}

// 	client := redis.NewClient(opt)
// 	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
// 	defer cancel()

// 	if err := client.Ping(ctx).Err(); err != nil {
// 		log.Println("InitRedis: ping failed:", err)
// 		return err
// 	}

// 	RedisClient = client
// 	log.Println("InitRedis: connected to redis at", addr)
// 	return nil
// }

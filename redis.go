package main

import (
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/spf13/viper"
)

var redisClient *redis.Client

func InitRedis() {
	redisClient = redis.NewClient(&redis.Options{
		Addr:     viper.GetString("REDIS_HOST"),
		Password: viper.GetString("REDIS_PASSWORD"),
		DB:       0,
	})

	for i := 0; i < 10; i++ {
		if err := redisClient.Ping(redisClient.Context()).Err(); err == nil {
			log.Println("Redis connected")
			return
		}
		log.Printf("Waiting for Redis (%d/10)", i+1)
		time.Sleep(2 * time.Second)
	}

}

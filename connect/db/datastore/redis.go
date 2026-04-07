package datastore

import (
	"os"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient() *redis.Client {

	rdb := redis.NewClient(&redis.Options{
		Addr:     "redis-13151.c292.ap-southeast-1-1.ec2.cloud.redislabs.com:13151",
		Username: "default",
		Password: "1z8yTERTGUedlN8ZByFgHQOzdOjW3lMi",
		DB:       0,
	})

	return rdb
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

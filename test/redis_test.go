package test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/AbePhh/gin-gorm-oj/models"
	"github.com/go-redis/redis"
)

var ctx = context.Background()

func TestSetRedis(t *testing.T) {

	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
	rdb.Set("name", "code", time.Second*10)

}

func TestGetRedis(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
	str, _ := rdb.Get("name").Result()
	fmt.Printf("str: %v\n", str)
}

func TestGetRedisByModel(t *testing.T) {

	str, _ := models.RDB.Get("name").Result()
	fmt.Printf("str: %v\n", str)
}

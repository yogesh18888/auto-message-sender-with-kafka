package database

import (
	"auto-message-sender-insider-project/config"
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
	"github.com/romana/rlog"
)

var (
	RedisClient *redis.Client
	Ctx         = context.Background()
)

func InitRedis(serverConfig *config.Config) {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     serverConfig.RedisConfig.Address + ":" + strconv.Itoa(serverConfig.RedisConfig.Port),
		Password: "",
		DB:       serverConfig.RedisConfig.DB,
	})

	// Test connection
	_, err := RedisClient.Ping(Ctx).Result()
	if err != nil {
		rlog.Critical(fmt.Sprintf("Failed to connect to Redis: %v", err))
	}
	rlog.Info("Connected to Redis successfully!")
}

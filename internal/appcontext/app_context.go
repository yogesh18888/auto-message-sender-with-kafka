package appcontext

import (
	"auto-message-sender-insider-project/config"
	"database/sql"

	"github.com/redis/go-redis/v9"
)

type AppContext struct {
	DB           *sql.DB
	RedisClient  *redis.Client
	ServerConfig *config.Config
}

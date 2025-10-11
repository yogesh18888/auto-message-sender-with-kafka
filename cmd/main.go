package main

import (
	"auto-message-sender-insider-project/config"
	"auto-message-sender-insider-project/internal/api"
	"auto-message-sender-insider-project/internal/appcontext"
	"auto-message-sender-insider-project/internal/database"
	"auto-message-sender-insider-project/internal/scheduler"
	"flag"

	"github.com/gin-gonic/gin"
	"github.com/romana/rlog"
)

var (
	configFile = flag.String("config", "../../server-dev.yaml", "path to config file")
)

func main() {
	// To run in development environment IDE:
	// go run cmd/main.go -config config/server-dev.yaml

	flag.Parse()
	serverConfig := config.LoadConfig(*configFile)
	rlog.Info("DB Host = ", serverConfig.DBServerConfig.Host)
	rlog.Info("DB Port = ", serverConfig.DBServerConfig.Port)
	database.ConnectDB(serverConfig)

	database.InitRedis(serverConfig)

	appCtx := &appcontext.AppContext{
		DB:           database.DatabaseConnection,
		RedisClient:  database.RedisClient,
		ServerConfig: serverConfig,
	}

	dataLoadErr := database.LoadDemoData(appCtx.DB)
	if dataLoadErr != nil {
		rlog.Error(dataLoadErr)
	}

	scheduler.StartScheduler(appCtx) // Start sending 2 messages every 2 minutes

	r := gin.Default()
	api.SetupRoutes(r, appCtx)
	r.Run(":8080")
}

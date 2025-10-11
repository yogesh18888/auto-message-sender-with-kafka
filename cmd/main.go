// @title Message Scheduler API
// @version 1.0
// @description System for sending messages at given interval & list all sent messages
// @host localhost:8080
// @BasePath /
// @schemes http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and your JWT token.

package main

import (
	"auto-message-sender-insider-project/config"
	_ "auto-message-sender-insider-project/docs" // <-- important: generated docs package
	"auto-message-sender-insider-project/internal/api"
	"auto-message-sender-insider-project/internal/appcontext"
	"auto-message-sender-insider-project/internal/database"
	"auto-message-sender-insider-project/internal/scheduler"
	"flag"

	"github.com/gin-gonic/gin"
	"github.com/romana/rlog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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

	if serverConfig.Environment != nil && *serverConfig.Environment == "dev" {
		dataLoadErr := database.LoadDemoData(appCtx.DB)
		if dataLoadErr != nil {
			rlog.Error(dataLoadErr)
		}
	}

	scheduler.StartScheduler(appCtx) // Start sending 2 messages every 2 minutes

	r := gin.Default()
	api.SetupRoutes(r, appCtx)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":8080")
}

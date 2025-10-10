package main

import (
	"auto-message-sender-insider-project/config"
	"auto-message-sender-insider-project/internal/api"
	"auto-message-sender-insider-project/internal/database"
	"auto-message-sender-insider-project/internal/scheduler"
	"flag"

	"github.com/gin-gonic/gin"
	"github.com/romana/rlog"
)

var configFile = flag.String("config", "../../server-dev.yaml", "path to config file")

func main() {
	// To run in development environment IDE:
	// go run cmd/main.go -config config/server-dev.yaml

	flag.Parse()
	serverConfig := config.LoadConfig(*configFile)
	rlog.Info("SQL Host = ", serverConfig.DBServerConfig.Host)
	rlog.Info("SQL Port = ", serverConfig.DBServerConfig.Port)
	database.ConnectDB(serverConfig)

	scheduler.StartScheduler(database.DatabaseConnection) // Start sending 2 messages every 2 minutes

	r := gin.Default()
	api.SetupRoutes(r, database.DatabaseConnection)
	r.Run(":8080")
}

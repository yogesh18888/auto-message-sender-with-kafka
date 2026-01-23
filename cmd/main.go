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
	"os"
	"time"

	"context"

	"github.com/gin-gonic/gin"
	"github.com/romana/rlog"
	"github.com/segmentio/kafka-go"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

var (
	configFile = flag.String("config", "/app/config/server-dev.yaml", "path to config file")
)

func main() {
	flag.Parse()
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = *configFile
	}
	serverConfig := config.LoadConfig(*configFile)

	dbErr := database.ConnectDB(serverConfig)
	if dbErr != nil {
		rlog.Error(dbErr)
		os.Exit(1)
	}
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

	scheduler.StartScheduler(appCtx)

	r := gin.Default()
	api.SetupRoutes(r, appCtx)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":8080")

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "messages",
		GroupID: "debug-consumer",
	})
	for {
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			rlog.Error(err)
		}
		rlog.Printf("Kafka message: %s\n", string(msg.Value))
		time.Sleep(time.Second * 2)
	}
}

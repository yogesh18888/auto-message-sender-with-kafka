package api

import (
	"auto-message-sender-insider-project/internal/database"
	"auto-message-sender-insider-project/internal/scheduler"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, dbConn *sql.DB) {
	r.POST("/start", AuthMiddleware(), func(c *gin.Context) {
		go scheduler.StartScheduler(dbConn)
		c.JSON(200, gin.H{"message": "Scheduler started"})
	})

	r.POST("/stop", AuthMiddleware(), func(c *gin.Context) {
		scheduler.StopScheduler()
		c.JSON(200, gin.H{"message": "Scheduler stopped"})
	})

	r.GET("/messages/sent", func(c *gin.Context) {
		var sent []database.Message
		//dbConn.Where("sent = true").Find(&sent)
		c.JSON(200, sent)
	})
}

// Define your middleware
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token != "Bearer secret-token" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

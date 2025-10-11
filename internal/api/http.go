package api

import (
	"auto-message-sender-insider-project/internal/appcontext"
	"auto-message-sender-insider-project/internal/database"
	"auto-message-sender-insider-project/internal/scheduler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, appCtx *appcontext.AppContext) {
	r.POST("/start", AuthMiddleware(), func(c *gin.Context) {
		go scheduler.StartScheduler(appCtx)
		c.JSON(200, gin.H{"message": "Scheduler started"})
	})

	r.POST("/stop", AuthMiddleware(), func(c *gin.Context) {
		scheduler.StopScheduler()
		c.JSON(200, gin.H{"message": "Scheduler stopped"})
	})

	r.GET("/messages/sent", func(c *gin.Context) {
		rows, err := appCtx.DB.Query(`SELECT id, to_phone, content, sent, sent_at, message_id FROM messages WHERE sent = true`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query sent messages"})
			return
		}
		defer rows.Close()

		var sent []database.Message
		for rows.Next() {
			var m database.Message
			err := rows.Scan(&m.ID, &m.ToPhone, &m.Content, &m.Sent, &m.SentAt, &m.MessageID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan sent messages"})
				return
			}
			sent = append(sent, m)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iterating rows"})
			return
		}

		c.JSON(http.StatusOK, sent)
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

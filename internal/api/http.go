// Package api handles HTTP route definitions for the Message Scheduler API.
// @tag.name Scheduler
// @tag.description Endpoints for starting and stopping the message scheduler.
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
		StartSchedulerHandler(c, appCtx)
	})

	r.POST("/stop", AuthMiddleware(), func(c *gin.Context) {
		StopSchedulerHandler(c)
	})

	r.GET("/messages/sent", func(c *gin.Context) {
		GetSentMessagesHandler(c, appCtx)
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

// StartSchedulerHandler godoc
// @Summary Starts the message scheduler
// @Description Triggers the background job that sends scheduled messages.
// @Description **Note:** Set header `Authorization` with value `Bearer secret-token`
// @Tags Scheduler
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} SchedulerResponse
// @Failure 401 {object} SchedulerResponse
// @Router /start [post]
func StartSchedulerHandler(c *gin.Context, appCtx *appcontext.AppContext) {
	go scheduler.StartScheduler(appCtx)
	c.JSON(http.StatusOK, SchedulerResponse{Message: "Scheduler started"})
}

// StopSchedulerHandler godoc
// @Summary Stops the message scheduler
// @Description **Note:** Set header `Authorization` with value `Bearer secret-token`
// @Tags Scheduler
// @Security BearerAuth
// @Produce json
// @Success 200 {object} SchedulerResponse
// @Failure 401 {object} SchedulerResponse
// @Router /stop [post]
func StopSchedulerHandler(c *gin.Context) {
	scheduler.StopScheduler()
	c.JSON(http.StatusOK, SchedulerResponse{Message: "Scheduler stopped"})
}

// GetSentMessagesHandler godoc
// @Summary List sent messages
// @Description Returns all messages marked as sent
// @Tags Messages
// @Produce json
// @Success 200 {array} database.Message
// @Router /messages/sent [get]
func GetSentMessagesHandler(c *gin.Context, appCtx *appcontext.AppContext) {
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
}

// SchedulerResponse represents the JSON response for starting/stopping scheduler
type SchedulerResponse struct {
	Message string `json:"message"`
}

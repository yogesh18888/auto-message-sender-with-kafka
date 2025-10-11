package service

import (
	"auto-message-sender-insider-project/internal/appcontext"
	"auto-message-sender-insider-project/internal/database"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/romana/rlog"
)

const webhookURL = "https://webhook.site/5d06f938-94d1-4667-8ad8-fbbd0cc6aaa5"
const authKey = "INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo"

var (
	Ctx = context.Background()
)

func ProcessMessages(appCtx *appcontext.AppContext) {
	rlog.Info("processing messages")
	// Step 1: Query up to 2 unsent messages
	rows, err := appCtx.DB.Query(`SELECT id, to_phone, content FROM messages WHERE sent = false LIMIT 2`)
	if err != nil {
		rlog.Error(fmt.Sprintf("Error querying unsent messages: %v\n", err))
		return
	}
	defer rows.Close()

	var messages []database.Message
	for rows.Next() {
		var m database.Message
		if err := rows.Scan(&m.ID, &m.ToPhone, &m.Content); err != nil {
			rlog.Error(fmt.Sprintf("Error scanning row: %v\n", err))
			continue
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		rlog.Error(fmt.Sprintf("Error iterating rows: %v\n", err))
	}

	// Step 2: Send messages and update DB
	for _, msg := range messages {
		respMsgId, err := sendMessage(msg)
		rlog.Info("response msgId:", respMsgId)
		if err == nil {
			now := time.Now()
			_, err := appCtx.DB.Exec(
				`UPDATE messages 
				SET sent = true, sent_at = $1, message_id = $2
				WHERE id = $3`,
				now, respMsgId, msg.ID)

			if err != nil {
				rlog.Error(fmt.Sprintf("Error updating message status for ID %d: %v\n", msg.ID, err))
			} else {
				rlog.Info(fmt.Sprintf("Message ID %d marked as sent.\n", msg.ID))
				// Check if Redis client is available and server is reachable
				if appCtx.RedisClient != nil {
					_, err := appCtx.RedisClient.Ping(Ctx).Result()
					if err != nil {
						rlog.Warn("Redis not available, skipping caching:", err)
					} else {
						cacheKey := fmt.Sprintf("message:%d", msg.ID)
						cacheValue := fmt.Sprintf("%s|%s", respMsgId, now.Format(time.RFC3339))

						err := appCtx.RedisClient.Set(Ctx, cacheKey, cacheValue, 24*time.Hour).Err()
						if err != nil {
							rlog.Error("Failed to cache message:", err)
						} else {
							rlog.Info("Cached message:", cacheKey)
						}
					}
				} else {
					rlog.Warn("Redis client not initialized, skipping caching")
				}
			}
		}
	}
}

func sendMessage(msg database.Message) (string, error) {
	body, _ := json.Marshal(map[string]string{
		"to":      msg.ToPhone,
		"content": msg.Content,
	})

	req, _ := http.NewRequest("POST", webhookURL, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-ins-auth-key", authKey)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		rlog.Error(fmt.Sprintf("Failed to send message ID %d: %v\n", msg.ID, err))
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		rlog.Error(fmt.Sprintf("Response status code is other than expected for message ID %d: status code %d\n", msg.ID, resp.StatusCode))
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Simulate: Read and parse response
	var responseBody struct {
		MessageID string `json:"messageId"`
		Status    string `json:"message"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		rlog.Error(fmt.Sprintf("Failed to decode webhook response for message ID %d: %v\n", msg.ID, err))
		return "", err
	}
	rlog.Info("Response body:", responseBody)
	// sending unique id at application level as we are not getting actual id from free version of webhook.site
	return uuid.New().String(), nil
}

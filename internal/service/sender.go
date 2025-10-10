package service

import (
	"auto-message-sender-insider-project/internal/database"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/romana/rlog"
)

const webhookURL = "https://webhook.site/5d06f938-94d1-4667-8ad8-fbbd0cc6aaa5"
const authKey = "INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo"

func ProcessMessages(dbConn *sql.DB) {
	// Step 1: Query up to 2 unsent messages
	rows, err := dbConn.Query(`SELECT id, to_phone, content FROM messages WHERE sent = false LIMIT 2`)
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
		if sendMessage(msg) {
			now := time.Now()
			messageID := fmt.Sprintf("msg_%d", msg.ID) // Replace with actual ID from webhook if available

			_, err := dbConn.Exec(`
				UPDATE messages 
				SET sent = true, sent_at = $1, message_id = $2
				WHERE id = $3
			`, now, messageID, msg.ID)

			if err != nil {
				rlog.Error(fmt.Sprintf("Error updating message status for ID %d: %v\n", msg.ID, err))
			} else {
				rlog.Info(fmt.Sprintf("Message ID %d marked as sent.\n", msg.ID))
				// TODO: Cache messageID to Redis if needed
			}
		}
	}
}

func sendMessage(msg database.Message) bool {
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
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

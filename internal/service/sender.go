package service

import (
	"auto-message-sender-insider-project/internal/appcontext"
	"auto-message-sender-insider-project/internal/database"
	kafkaproducer "auto-message-sender-insider-project/internal/kafka"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/romana/rlog"
)

var (
	Ctx = context.Background()
)

const (
	kafkaBroker = "localhost:9092" //"kafka:9092"
	kafkaTopic  = "messages"
)

func ProcessMessages(appCtx *appcontext.AppContext) {
	rlog.Info("processing messages")

	// Init Kafka producer (ideally singleton, simplified here)
	producer := kafkaproducer.NewProducer(kafkaBroker, kafkaTopic)
	defer producer.Close()

	rows, err := appCtx.DB.Query(`
		SELECT id, to_phone, content 
		FROM messages 
		WHERE sent = false 
		LIMIT 2`)
	if err != nil {
		rlog.Error("Error querying unsent messages:", err)
		return
	}
	defer rows.Close()

	var messages []database.Message
	for rows.Next() {
		var m database.Message
		if err := rows.Scan(&m.ID, &m.ToPhone, &m.Content); err != nil {
			rlog.Error("Error scanning row:", err)
			continue
		}
		messages = append(messages, m)
	}

	for _, msg := range messages {
		messageID := uuid.New().String()

		err := sendToKafka(producer, msg, messageID)
		if err != nil {
			rlog.Error("Failed to publish message:", err)
			continue
		}

		now := time.Now()
		_, err = appCtx.DB.Exec(
			`UPDATE messages
			 SET sent = true, sent_at = $1, message_id = $2
			 WHERE id = $3`,
			now, messageID, msg.ID,
		)

		if err != nil {
			rlog.Error("DB update failed for message ID:", msg.ID, err)
			continue
		}

		rlog.Info(fmt.Sprintf("Message ID %d sent to Kafka", msg.ID))

		// Redis caching (unchanged)
		if appCtx.RedisClient != nil {
			if _, err := appCtx.RedisClient.Ping(Ctx).Result(); err == nil {
				cacheKey := fmt.Sprintf("message:%d", msg.ID)
				cacheValue := fmt.Sprintf("%s|%s", messageID, now.Format(time.RFC3339))
				_ = appCtx.RedisClient.Set(Ctx, cacheKey, cacheValue, 24*time.Hour).Err()
			}
		}
	}
}

func sendToKafka(producer *kafkaproducer.Producer, msg database.Message, messageID string) error {
	rlog.Info("sendToKafka: ", msg.ID)
	payload := map[string]interface{}{
		"id":         msg.ID,
		"to_phone":   msg.ToPhone,
		"content":    msg.Content,
		"sent":       false,
		"message_id": messageID,
	}

	return producer.Send(Ctx, fmt.Sprintf("msg-%d", msg.ID), payload)
}

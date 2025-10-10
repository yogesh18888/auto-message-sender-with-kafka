package database

import (
	"time"
)

type Message struct {
	ID        int
	ToPhone   string
	Content   string
	Sent      bool
	SentAt    *time.Time
	MessageID *string
}

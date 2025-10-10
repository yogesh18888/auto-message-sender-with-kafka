package scheduler

import (
	"auto-message-sender-insider-project/internal/service"
	"database/sql"
	"time"
)

var stopChan = make(chan bool)

func StartScheduler(db *sql.DB) {
	ticker := time.NewTicker(2 * time.Minute)

	go func() {
		for {
			select {
			case <-ticker.C:
				service.ProcessMessages(db)
			case <-stopChan:
				ticker.Stop()
				return
			}
		}
	}()
}

func StopScheduler() {
	stopChan <- true
}

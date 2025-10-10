package scheduler

import (
	"auto-message-sender-insider-project/internal/service"
	"database/sql"
	"time"

	"github.com/romana/rlog"
)

var stopChan = make(chan bool)

func StartScheduler(db *sql.DB) {
	ticker := time.NewTicker(1 * time.Minute)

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
	rlog.Info("stop request received")
	stopChan <- true
}

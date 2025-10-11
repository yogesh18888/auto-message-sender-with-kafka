package scheduler

import (
	"auto-message-sender-insider-project/internal/appcontext"
	"auto-message-sender-insider-project/internal/service"
	"time"

	"github.com/romana/rlog"
)

var stopChan = make(chan bool)

func StartScheduler(appCtx *appcontext.AppContext) {
	interval := appCtx.ServerConfig.MsgSendingInterval
	ticker := time.NewTicker(time.Duration(interval) * time.Minute)

	go func() {
		for {
			select {
			case <-ticker.C:
				service.ProcessMessages(appCtx)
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

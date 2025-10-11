package scheduler

import (
	"auto-message-sender-insider-project/internal/appcontext"
	"auto-message-sender-insider-project/internal/service"
	"time"

	"github.com/romana/rlog"
)

var stopChan = make(chan bool)

// StartScheduler godoc
// @Summary Starts the message scheduler at particlar interval
// @Description Triggers the background job in startup that sends scheduled messages
// @Tags Scheduler
func StartScheduler(appCtx *appcontext.AppContext) {
	var interval *int
	if appCtx.ServerConfig.MsgSendingInterval != nil && *appCtx.ServerConfig.MsgSendingInterval > 0 {
		interval = appCtx.ServerConfig.MsgSendingInterval
	} else {
		defaultInterval := 2
		interval = &defaultInterval
	}

	ticker := time.NewTicker(time.Duration(*interval) * time.Minute)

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

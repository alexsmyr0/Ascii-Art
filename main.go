package main

import (
	"ascii-art/internal/service/local"
	"ascii-art/internal/service/remote"
	"ascii-art/internal/util"
	"ascii-art/pkg/app"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := util.LoadConfig()
	if err != nil {
		util.LogFatal(err)
	}

	monitor := util.NewHeartbeatMonitor(10*time.Second, 5*time.Second)
	monitor.Start()
	defer monitor.Stop()

	var application app.Application
	switch cfg.AppMode {
	case util.ModeRemote:
		application = remote.NewRemoteApp(monitor, cfg)
	case util.ModeLocal:
		application = local.NewLocalApp(monitor, cfg)
	default:
		util.LogFatal(errors.New("unknown application mode"))
	}
	go application.Start()

	// Option 1: Wait on the application's shutdown channel.
	shutdownChan := application.ShutdownChannel()

	// Option 2: Combine with OS signal handling for graceful shutdown.
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-shutdownChan:
		util.LogString("Application shutdown signal received.")
	case sig := <-sigChan:
		util.LogString("Received OS signal: %v", sig)
		go application.Terminate()
		// Optionally, wait for shutdownChan after calling Stop().
		<-shutdownChan
	}
}

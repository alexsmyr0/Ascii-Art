package local

import (
	"ascii-art/internal/data/input"
	"ascii-art/internal/render"
	"ascii-art/internal/repository"
	"ascii-art/internal/util"
	"ascii-art/pkg/app"
	"fmt"
	"os"
	"time"
)

// LocalApp implements Application for CLI mode.
type LocalApp struct {
	app.BaseApp
	shutdown chan struct{}
}

func NewLocalApp(monitor *util.HeartbeatMonitor, cfg *util.Config) app.Application {
	localApp := &LocalApp{
		BaseApp: app.BaseApp{
			Monitor: monitor,
			Config:  cfg,
		},
		shutdown: make(chan struct{}),
	}
	monitor.Register(util.ModeLocal, util.ServiceCallbacks{
		OnDown:    localApp.onServiceDown,
		OnRecover: localApp.onServiceRecovered,
	})
	return localApp
}

func (c *LocalApp) Start() {
	//defer c.Stop()
	c.BaseApp.InitializeAppComponents()
	go c.heartbeatLoop()
	util.LogString("Local application started.")
	args := os.Args[1:]
	parser := input.NewParser(args)
	data, err := parser.ParseInput()
	if err != nil {
		util.LogFatal(err)
		return
	}
	store := repository.NewMemoryStorage()
	for _, entry := range data {
		if err := store.SetEntry(entry); err != nil {
			util.AssertError(err)
			break
		}
	}
	w, _ := util.GetTerminalWidth()
	w = 180
	display := render.NewTeletypeDisplay(" ", uint(w), os.Stdout)
	display.Render(store)
	c.Terminate()
}

//func (c *LocalApp) Stop() {
//}

func (r *LocalApp) Terminate() {
	if r.shutdown == nil {
		return
	}
	//	r.Stop()
	r.shutdown <- struct{}{}
	close(r.shutdown)
}
func (r *LocalApp) ShutdownChannel() <-chan struct{} {
	return r.shutdown
}

func (c *LocalApp) heartbeatLoop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.Monitor.Beat(util.ModeLocal)
		case <-c.shutdown:
			return
		}
	}
}

func (c *LocalApp) onServiceDown() {
	fmt.Print("down")
}

func (c *LocalApp) onServiceRecovered() {}

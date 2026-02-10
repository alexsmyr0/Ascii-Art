package app

import (
	"ascii-art/internal/data/font"
	"ascii-art/internal/util"
)

// Application defines methods for starting and stopping the app.
type Application interface {
	Start()
	//Stop()
	ShutdownChannel() <-chan struct{}
	Terminate()
}

// BaseApp holds shared components and configuration.
type BaseApp struct {
	Components []interface{}
	Monitor    *util.HeartbeatMonitor
	Config     *util.Config
}

// InitializeAppComponents initializes core components.
func (app *BaseApp) InitializeAppComponents() {
	app.Components = make([]interface{}, 0)
	app.Components = append(app.Components, font.LoadFonts())
}

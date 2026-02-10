package util

import (
	"log"
	"os"
	"sync"
)

var (
	logger     *log.Logger
	loggerOnce sync.Once
)

// GetLogger configures and returns a singleton logger instance.
func getLogger() *log.Logger {
	loggerOnce.Do(func() {
		cfg, _ := LoadConfig()
		flags := log.Ldate | log.Ltime
		if cfg.DebugMode {
			flags |= log.Lshortfile
		}
		logger = log.New(os.Stdout, "", flags)
	})
	return logger
}

func LogString(format string, args ...interface{}) {
	if cfg, err := LoadConfig(); err == nil {
		if cfg.AppMode != ModeLocal || cfg.DebugMode {
			getLogger().Printf(format, args...)
		}
	}
}

func LogFatal(fatal error) {
	getLogger().Fatal(fatal)
}

// AssertError logs the error and panics in debug mode.
func AssertError(err error) {
	if err != nil {
		cfg, _ := LoadConfig()
		if cfg.DebugMode {
			getLogger().Panicf("Assertion failed: %v", err)
		} else {
			getLogger().Printf("Error: %v", err)
		}
	}
}

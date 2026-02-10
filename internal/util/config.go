package util

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

const (
	ModeLocal  = "TERMINAL"
	ModeRemote = "WEB"
)

// Config holds application configuration values.
type Config struct {
	BindIP    string
	BindPort  int
	DebugMode bool
	LogLevel  string
	AppMode   string
	Web       WebConfig
}

// WebConfig holds configuration for web components.
type WebConfig struct {
	TemplatePath string
}

var (
	config     *Config
	configOnce sync.Once
)

// LoadConfig loads necessary configurations or resources.
func LoadConfig() (*Config, error) {
	var err error
	configOnce.Do(func() {
		cfg := &Config{
			BindIP:    getEnv("HOST", "0.0.0.0"),
			BindPort:  getEnvAsInt("PORT", 8080),
			DebugMode: getEnvAsBool("DEBUG", false),
			LogLevel:  getEnv("LOG_LEVEL", "info"),
			AppMode:   strings.ToUpper(getEnv("APP_MODE", ModeLocal)),
			Web: WebConfig{
				TemplatePath: getEnv("TEMPLATE_PATH", "templates/"),
			},
		}
		if cfg.BindPort < 1 || cfg.BindPort > 65535 {
			err = fmt.Errorf("invalid port number: %d", cfg.BindPort)
			return
		}
		switch cfg.AppMode {
		case ModeRemote, ModeLocal:
		default:
			err = fmt.Errorf("unknown application mode: %s", cfg.AppMode)
			return
		}
		config = cfg
	})
	return config, err
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	strValue := getEnv(key, "")
	if value, err := strconv.Atoi(strValue); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if _, exists := os.LookupEnv(key); exists {
		return true
	}
	return defaultValue
}

// Address returns the bind address in "IP:Port" format.
func (c *Config) Address() string {
	return c.BindIP + ":" + strconv.Itoa(c.BindPort)
}

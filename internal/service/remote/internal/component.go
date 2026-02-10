package internal

import (
	"ascii-art/internal/util"
	"html/template"
	"log"
	"sync"
)

var instance *RemoteComponents
var once sync.Once

// RemoteComponents holds remote-specific resources.
type RemoteComponents struct {
	templates *template.Template
}

// LoadRemoteComponents parses the HTML templates (for example, index.html)
// and returns a singleton instance of RemoteComponents.
func LoadRemoteComponents() *RemoteComponents {
	once.Do(func() {
		cfg, err := util.LoadConfig()
		if err != nil {
			log.Fatalf("Failed to load configuration: %v", err)
		}
		// Parse the templates from the configured templates path.
		tmpl, err := template.ParseFiles(cfg.Web.TemplatePath + "index.html")
		if err != nil {
			log.Fatalf("Error parsing templates: %v", err)
		}
		instance = &RemoteComponents{
			templates: tmpl,
		}
	})
	return instance
}

func (rc *RemoteComponents) GetTemplates() *template.Template {
	return rc.templates
}

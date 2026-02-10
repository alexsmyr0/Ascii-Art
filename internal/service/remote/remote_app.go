package remote

import (
	"ascii-art/internal/data/font"
	"ascii-art/internal/data/input"
	"ascii-art/internal/render"
	"ascii-art/internal/repository"
	"ascii-art/internal/service/remote/internal"
	"ascii-art/internal/util"
	"ascii-art/pkg/app"
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type RemoteApp struct {
	app.BaseApp
	server   *http.Server
	mu       sync.RWMutex
	shutdown chan struct{}
}

func NewRemoteApp(monitor *util.HeartbeatMonitor, cfg *util.Config) app.Application {
	ra := &RemoteApp{
		BaseApp: app.BaseApp{
			Monitor: monitor,
			Config:  cfg,
		},
		shutdown: nil,
	}
	monitor.Register(util.ModeRemote, util.ServiceCallbacks{
		OnDown:    ra.onServiceDown,
		OnRecover: ra.onServiceRecovered,
	})
	ra.server = &http.Server{
		Addr:    cfg.Address(),
		Handler: nil,
	}
	return ra
}

func (r *RemoteApp) Start() {
	r.shutdown = make(chan struct{})
	r.BaseApp.InitializeAppComponents()
	if err := r.initRemoteComponents(); err != nil {
		util.LogFatal(err)
	}
	r.server.Handler = r.createRouter()
	go r.heartbeatLoop()
	r.runServer()
}

func (r *RemoteApp) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	r.server.Shutdown(ctx)
}

func (r *RemoteApp) ShutdownChannel() <-chan struct{} {
	return r.shutdown
}

func (r *RemoteApp) Terminate() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.shutdown == nil {
		return
	}
	r.Stop()
	r.shutdown <- struct{}{}
	close(r.shutdown)
}

func (r *RemoteApp) runServer() {
	util.LogString("Remote server started at %s", r.Config.Address())
	if err := r.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		util.LogString("Server error: %v", err)
	}
}

func (r *RemoteApp) heartbeatLoop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			resp, err := http.Get("http://" + r.Config.Address() + "/health")
			if err != nil {
				continue
			}
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				r.Monitor.Beat(util.ModeRemote)
			}
		case <-r.shutdown:
			return
		}
	}
}

func (r *RemoteApp) onServiceDown() {
	util.LogString("Remote service reported down. Restarting...")
	r.Stop()
	r.Start()
}

func (r *RemoteApp) onServiceRecovered() {
	util.LogString("Remote service has recovered.")
}

func (r *RemoteApp) initRemoteComponents() error {
	comp := internal.LoadRemoteComponents()
	if comp == nil {
		return fmt.Errorf("failed to initialize remote components")
	}
	r.BaseApp.Components = append(r.BaseApp.Components, comp)
	return nil
}

func (r *RemoteApp) createRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/index.htm", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, r.Config.Web.TemplatePath+"index.html")
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/shutdown", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusOK)
		r.Stop()
		close(r.shutdown)
	})
	mux.HandleFunc("/ascii-art", r.executeHandler)

	return mux
}

// executeHandler handles form submissions and renders ASCII art or displays errors inline.
func (app *RemoteApp) executeHandler(w http.ResponseWriter, r *http.Request) {
	// Ensure the core font is loaded.
	if _, err := font.LoadFonts().GetLetter("standard", 'A', ""); err != nil {
		http.Error(w, "500 - Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Parse the form data.
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Could not process form data", http.StatusBadRequest)
		return
	}

	dims := r.FormValue("dimensions")
	cmd := r.FormValue("cmd")
	if strings.ToLower(cmd) == "shutdown" {
		w.WriteHeader(http.StatusOK)
		app.Stop()
		close(app.shutdown)
		return
	}
	charCount, err := strconv.Atoi(dims)
	if err != nil || charCount <= 0 {
		http.Error(w, "Invalid dimensions provided", http.StatusBadRequest)
		return
	}

	// Try parsing the command input.
	parser := input.NewParser(strings.Fields(strings.TrimSpace(cmd)))
	data, err := parser.ParseInput()

	var outputHTML string

	// If there was an error during parsing, build an error message.
	if err != nil {
		outputHTML = fmt.Sprintf(`<div class="cmd-error"><pre>%s</pre></div>`, html.EscapeString(err.Error()))
	} else {
		// Otherwise, process the parsed data.
		store := repository.NewMemoryStorage()
		for _, entry := range data {
			if err := store.SetEntry(entry); err != nil {
				util.AssertError(err)
				break
			}
		}

		var builder strings.Builder
		td := render.NewTeletypeDisplay(" ", uint(charCount), &builder)
		td.Render(store)
		result := builder.String()
		outputHTML = fmt.Sprintf(`<div class="cmd-result"><pre>%s</pre></div>`, result)
	}

	resp := fmt.Sprintf(`
		%s
		<form hx-post="/ascii-art" hx-trigger="submit" hx-target="#terminal" hx-swap="beforeend">
			<div class="line">
				<span class="prompt">$</span>
				<input type="text" name="cmd" autocomplete="off" autofocus />
				<input type="hidden" name="dimensions" value="%d" />
			</div>
		</form>
	`, outputHTML, charCount)

	// Adjust the header and send the response.
	w.Header().Set("Content-Type", "text/html")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
	}
	_, _ = w.Write([]byte(resp))
}

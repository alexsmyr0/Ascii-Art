package util

import (
	"context"
	"sync"
	"time"
)

// ServiceCallbacks defines functions to call when a service goes down or recovers.
type ServiceCallbacks struct {
	OnDown    func()
	OnRecover func()
}

// ServiceState holds the last heartbeat and current state.
type ServiceState struct {
	LastBeat  time.Time
	WasDown   bool
	Callbacks ServiceCallbacks
}

// HeartbeatMonitor monitors the health of registered services.
type HeartbeatMonitor struct {
	mu       sync.RWMutex
	services map[string]*ServiceState
	ctx      context.Context
	cancel   context.CancelFunc
	timeout  time.Duration
	interval time.Duration
}

func NewHeartbeatMonitor(timeout, interval time.Duration) *HeartbeatMonitor {
	ctx, cancel := context.WithCancel(context.Background())
	return &HeartbeatMonitor{
		services: make(map[string]*ServiceState),
		ctx:      ctx,
		cancel:   cancel,
		timeout:  timeout,
		interval: interval,
	}
}

// Register adds a service with callbacks to the monitor.
func (h *HeartbeatMonitor) Register(service string, cb ServiceCallbacks) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.services[service] = &ServiceState{
		LastBeat:  time.Now(),
		Callbacks: cb,
	}
}

// Beat updates the heartbeat for a service.
func (h *HeartbeatMonitor) Beat(service string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if state, exists := h.services[service]; exists {
		state.LastBeat = time.Now()
	}
}

// Start begins the monitoring loop.
func (h *HeartbeatMonitor) Start() {
	go h.monitor()
}

// Stop terminates the monitoring loop.
func (h *HeartbeatMonitor) Stop() {
	h.cancel()
}

func (h *HeartbeatMonitor) monitor() {
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			h.checkStatus()
		case <-h.ctx.Done():
			return
		}
	}
}

func (h *HeartbeatMonitor) checkStatus() {
	h.mu.RLock()
	defer h.mu.RUnlock()
	now := time.Now()
	for _, state := range h.services {
		timeSince := now.Sub(state.LastBeat)
		isDown := timeSince > h.timeout
		if isDown && !state.WasDown {
			state.WasDown = true
			if state.Callbacks.OnDown != nil {
				go state.Callbacks.OnDown()
			}
		} else if !isDown && state.WasDown {
			state.WasDown = false
			if state.Callbacks.OnRecover != nil {
				go state.Callbacks.OnRecover()
			}
		}
	}
}

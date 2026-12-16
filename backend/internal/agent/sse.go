package agent

import (
	"sync"

	"sekura/backend/internal/domain"
)

// SSEHub broadcasts real-time AgentTrace events per caseID to active SSE listeners.
type SSEHub struct {
	mu          sync.RWMutex
	subscribers map[string]map[chan domain.AgentTrace]struct{}
}

// NewSSEHub creates an initialized SSEHub.
func NewSSEHub() *SSEHub {
	return &SSEHub{
		subscribers: make(map[string]map[chan domain.AgentTrace]struct{}),
	}
}

// Subscribe registers a listener channel for a specific caseID and returns a
// cancel function that unregisters and closes the channel.
func (h *SSEHub) Subscribe(caseID string) (<-chan domain.AgentTrace, func()) {
	ch := make(chan domain.AgentTrace, 64)

	h.mu.Lock()
	if h.subscribers[caseID] == nil {
		h.subscribers[caseID] = make(map[chan domain.AgentTrace]struct{})
	}
	h.subscribers[caseID][ch] = struct{}{}
	h.mu.Unlock()

	var once sync.Once
	cancel := func() {
		once.Do(func() {
			h.mu.Lock()
			if subs, ok := h.subscribers[caseID]; ok {
				if _, exists := subs[ch]; exists {
					delete(subs, ch)
					close(ch)
				}
				if len(subs) == 0 {
					delete(h.subscribers, caseID)
				}
			}
			h.mu.Unlock()
		})
	}

	return ch, cancel
}

// Publish sends a trace event to all active subscribers for caseID without blocking.
func (h *SSEHub) Publish(caseID string, trace domain.AgentTrace) {
	if h == nil {
		return
	}
	h.mu.RLock()
	subs := h.subscribers[caseID]
	for ch := range subs {
		select {
		case ch <- trace:
		default:
			// Drop if client buffer is full so agent execution never stalls.
		}
	}
	h.mu.RUnlock()
}

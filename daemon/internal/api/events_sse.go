package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
)

// EventHub diffuse en temps réel (SSE) les événements du moteur news vers La Planque.
type EventHub struct {
	mu      sync.RWMutex
	clients map[chan nodes.TriageEvent]struct{}
}

func NewEventHub() *EventHub {
	return &EventHub{
		clients: make(map[chan nodes.TriageEvent]struct{}),
	}
}

func (h *EventHub) Publish(ev nodes.TriageEvent) {
	if h == nil {
		return
	}
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.clients {
		select {
		case ch <- ev:
		default:
			// Client trop lent : ne jamais bloquer le pipeline.
		}
	}
}

func (h *EventHub) Subscribe() (chan nodes.TriageEvent, func()) {
	ch := make(chan nodes.TriageEvent, 32)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	var once sync.Once
	unsub := func() {
		once.Do(func() {
			h.mu.Lock()
			if _, ok := h.clients[ch]; ok {
				delete(h.clients, ch)
				close(ch)
			}
			h.mu.Unlock()
		})
	}
	return ch, unsub
}

// GET /api/events — flux Server-Sent Events temps réel vers La Planque.
func (srv *Server) streamEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "streaming SSE non supporté"})
		return
	}
	if srv.Events == nil {
		srv.Events = NewEventHub()
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsub := srv.Events.Subscribe()
	defer unsub()

	// Handshake immédiat.
	fmt.Fprintf(w, "event: connected\ndata: {\"ok\":true}\n\n")
	flusher.Flush()

	keepalive := time.NewTicker(25 * time.Second)
	defer keepalive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepalive.C:
			fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		case ev, open := <-ch:
			if !open {
				return
			}
			b, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, string(b))
			flusher.Flush()
		}
	}
}

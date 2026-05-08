// Package events provides a per-tenant Server-Sent Events hub.
// The hub sends lightweight signals (not menu data) to connected clients.
// Clients react by refetching GET /menu/full?v=VERSION from the server.
//
// Invalidation flow:
//  1. A write handler calls MergeCache or SetCache on MenuCache.
//  2. MenuCache increments the monotonic Version counter and returns the new version.
//  3. The handler calls hub.BroadcastMenuUpdate(tenantID, version).
//  4. Connected clients receive a "menu_updated" event and refetch the menu.
//
// This decouples the cache write from the HTTP delivery: the cache is always
// consistent; SSE is best-effort. A slow or disconnected client drops the event
// and will eventually refetch on the next page load or reconnect.
package events

import (
	"fmt"
	"log"
	"sync"
	"time"
)

const (
	heartbeatInterval = 30 * time.Second
	subscriberBufSize = 1
)

// Event is a Server-Sent Event formatted for direct HTTP response writing.
type Event struct {
	Type string
	Data string
}

func (e Event) String() string {
	return fmt.Sprintf("event: %s\ndata: %s\n\n", e.Type, e.Data)
}

type subscriber struct {
	ch chan Event
}

// Hub manages SSE subscribers grouped per tenant. Singleton.
// Per-tenant grouping means BroadcastMenuUpdate only fans out to the tenants
// whose menu actually changed — no cross-tenant signal leakage.
type Hub struct {
	mu          sync.RWMutex
	subscribers map[int]map[*subscriber]struct{}
	stopCh      chan struct{}
}

var (
	hubInstance *Hub
	hubOnce     sync.Once
)

// GetHub returns the process-wide Hub singleton.
func GetHub() *Hub {
	hubOnce.Do(func() {
		h := &Hub{
			subscribers: make(map[int]map[*subscriber]struct{}),
			stopCh:      make(chan struct{}),
		}
		go h.runHeartbeat()
		hubInstance = h
	})
	return hubInstance
}

// Subscribe registers a new SSE client for tenantID and returns its receive
// channel and an unsubscribe function. The caller must invoke unsubscribe when
// the HTTP connection closes (defer unsubscribe() in the handler).
func (h *Hub) Subscribe(tenantID int) (<-chan Event, func()) {
	sub := &subscriber{ch: make(chan Event, subscriberBufSize)}

	h.mu.Lock()
	if h.subscribers[tenantID] == nil {
		h.subscribers[tenantID] = make(map[*subscriber]struct{})
	}
	h.subscribers[tenantID][sub] = struct{}{}
	h.mu.Unlock()

	unsub := func() {
		h.mu.Lock()
		delete(h.subscribers[tenantID], sub)
		if len(h.subscribers[tenantID]) == 0 {
			delete(h.subscribers, tenantID)
		}
		h.mu.Unlock()
		for len(sub.ch) > 0 {
			<-sub.ch
		}
	}

	return sub.ch, unsub
}

// BroadcastMenuUpdate sends a menu_updated event with the new cache version to
// all SSE clients connected under tenantID. Called after every menu write.
// The version lets clients build a cache-busting URL: /menu/full?v=VERSION.
// Returns early if no clients are connected (common case — avoids lock contention).
func (h *Hub) BroadcastMenuUpdate(tenantID int, version int64) {
	n := h.ConnectedClients(tenantID)
	if n == 0 {
		return
	}
	h.broadcast(tenantID, Event{
		Type: "menu_updated",
		Data: fmt.Sprintf(`{"version":%d}`, version),
	})
	log.Printf("[SSE] menu_updated v%d → %d client(s) (tenant %d)", version, n, tenantID)
}

// ConnectedClients returns the number of active SSE connections for tenantID.
func (h *Hub) ConnectedClients(tenantID int) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subscribers[tenantID])
}

// Stop shuts down the heartbeat goroutine.
func (h *Hub) Stop() {
	select {
	case <-h.stopCh:
	default:
		close(h.stopCh)
	}
}

func (h *Hub) broadcast(tenantID int, event Event) {
	h.mu.RLock()
	subs := h.subscribers[tenantID]
	h.mu.RUnlock()

	for sub := range subs {
		select {
		case sub.ch <- event:
		default:
			// Slow or disconnected client: drop rather than block the writer.
		}
	}
}

func (h *Hub) runHeartbeat() {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()
	ping := Event{Type: "ping", Data: `{}`}
	for {
		select {
		case <-ticker.C:
			h.mu.RLock()
			tenantIDs := make([]int, 0, len(h.subscribers))
			for id := range h.subscribers {
				tenantIDs = append(tenantIDs, id)
			}
			h.mu.RUnlock()
			for _, id := range tenantIDs {
				h.broadcast(id, ping)
			}
		case <-h.stopCh:
			return
		}
	}
}

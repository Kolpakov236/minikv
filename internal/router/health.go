package router

import (
	"log"
	"net/http"
	"sync"
	"time"
)

// HealthChecker periodically pings every node's /health endpoint and keeps
// a thread-safe up/down status map for the proxy to consult.
type HealthChecker struct {
	nodes    []Node
	interval time.Duration
	client   *http.Client

	mu     sync.RWMutex
	status map[string]bool // node ID -> up
}

func NewHealthChecker(nodes []Node, interval time.Duration) *HealthChecker {
	status := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		status[n.ID] = true // assume up until first check
	}
	return &HealthChecker{
		nodes:    nodes,
		interval: interval,
		client:   &http.Client{Timeout: 2 * time.Second},
		status:   status,
	}
}

// Run blocks, checking node health on a ticker until ctx-less forever loop.
// Call it in its own goroutine.
func (h *HealthChecker) Run() {
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()

	h.checkAll() // initial check so status is accurate immediately
	for range ticker.C {
		h.checkAll()
	}
}

func (h *HealthChecker) checkAll() {
	for _, n := range h.nodes {
		up := h.ping(n)

		h.mu.Lock()
		wasUp := h.status[n.ID]
		h.status[n.ID] = up
		h.mu.Unlock()

		if wasUp && !up {
			log.Printf("[health] node %s (%s) went DOWN", n.ID, n.Addr)
		} else if !wasUp && up {
			log.Printf("[health] node %s (%s) is back UP", n.ID, n.Addr)
		}
	}
}

func (h *HealthChecker) ping(n Node) bool {
	resp, err := h.client.Get("http://" + n.Addr + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// IsUp reports the last known status of a node.
func (h *HealthChecker) IsUp(id string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.status[id]
}

// Snapshot returns a copy of the current status map, for the /status debug endpoint.
func (h *HealthChecker) Snapshot() map[string]bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make(map[string]bool, len(h.status))
	for k, v := range h.status {
		out[k] = v
	}
	return out
}

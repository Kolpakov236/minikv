package router

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// NewServer builds the router's HTTP handler: the client-facing PUT/GET/DELETE
// /kv/{key} API, plus GET /status for debugging shard/health state.
func NewServer(ring *Ring, health *HealthChecker, proxy *Proxy) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("PUT /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		if err := proxy.Put(key, string(body)); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("GET /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		value, err := proxy.Get(key)
		switch {
		case err == nil:
			w.Write([]byte(value))
		case errors.Is(err, ErrKeyNotFound):
			http.Error(w, "key not found", http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusBadGateway)
		}
	})

	mux.HandleFunc("DELETE /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if err := proxy.Delete(key); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		type nodeStatus struct {
			ID   string `json:"id"`
			Addr string `json:"addr"`
			Up   bool   `json:"up"`
		}
		snapshot := health.Snapshot()
		out := make([]nodeStatus, 0, len(ring.Nodes()))
		for _, n := range ring.Nodes() {
			out = append(out, nodeStatus{ID: n.ID, Addr: n.Addr, Up: snapshot[n.ID]})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})

	return mux
}

package node

import (
	"io"
	"log"
	"net/http"
)

// NewServer builds the HTTP handler for a storage node: PUT/GET/DELETE /kv/{key}
// plus GET /health for the router's health-checker.
func NewServer(id string, store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("PUT /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		store.Put(key, string(body))
		log.Printf("[node %s] PUT key=%q", id, key)
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("GET /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		value, ok := store.Get(key)
		if !ok {
			http.Error(w, "key not found", http.StatusNotFound)
			return
		}
		log.Printf("[node %s] GET key=%q", id, key)
		w.Write([]byte(value))
	})

	mux.HandleFunc("DELETE /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		store.Delete(key)
		log.Printf("[node %s] DELETE key=%q", id, key)
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return mux
}

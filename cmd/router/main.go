package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/Kolpakov236/minikv/internal/router"
)

func main() {
	addr := flag.String("addr", ":8000", "address to listen on")
	configPath := flag.String("config", "configs/nodes.json", "path to nodes JSON config")
	healthInterval := flag.Duration("health-interval", 3*time.Second, "interval between node health checks")
	flag.Parse()

	nodes, err := router.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("[router] failed to load config: %v", err)
	}

	ring := router.NewRing(nodes)
	health := router.NewHealthChecker(nodes, *healthInterval)
	go health.Run()

	proxy := router.NewProxy(ring, health)
	handler := router.NewServer(ring, health, proxy)

	log.Printf("[router] listening on %s, tracking %d nodes", *addr, len(nodes))
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("[router] server error: %v", err)
	}
}

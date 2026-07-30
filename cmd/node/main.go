package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/Kolpakov236/minikv/internal/node"
)

func main() {
	id := flag.String("id", "node1", "node identifier, used in logs")
	addr := flag.String("addr", ":8001", "address to listen on")
	flag.Parse()

	store := node.NewStore()
	handler := node.NewServer(*id, store)

	log.Printf("[node %s] listening on %s", *id, *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("[node %s] server error: %v", *id, err)
	}
}

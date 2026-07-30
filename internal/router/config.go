package router

import (
	"encoding/json"
	"fmt"
	"os"
)

// Node describes one storage node the router can talk to.
type Node struct {
	ID   string `json:"id"`
	Addr string `json:"addr"`
}

// LoadConfig reads the list of nodes from a JSON file, e.g.:
// [{"id":"node1","addr":"localhost:8001"}, ...]
func LoadConfig(path string) ([]Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}

	var nodes []Node
	if err := json.Unmarshal(data, &nodes); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	if len(nodes) < 2 {
		return nil, fmt.Errorf("config %s must list at least 2 nodes for replication", path)
	}
	return nodes, nil
}

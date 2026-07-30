package router

import "hash/fnv"

// Ring maps keys to a primary node index and a replica node index,
// via hash(key) % N. Not consistent hashing — adding/removing nodes
// reshuffles the mapping, which is an accepted tradeoff for the MVP.
type Ring struct {
	nodes []Node
}

func NewRing(nodes []Node) *Ring {
	return &Ring{nodes: nodes}
}

func (r *Ring) Nodes() []Node {
	return r.nodes
}

// Primary returns the index of the node that owns the key's shard.
func (r *Ring) Primary(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32()) % len(r.nodes)
}

// Replica returns the index of the node holding the replica for a given
// primary index: the next node in the ring.
func (r *Ring) Replica(primary int) int {
	return (primary + 1) % len(r.nodes)
}

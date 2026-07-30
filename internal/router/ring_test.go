package router

import (
	"strconv"
	"testing"
)

func testNodes() []Node {
	return []Node{
		{ID: "node1", Addr: "localhost:8001"},
		{ID: "node2", Addr: "localhost:8002"},
		{ID: "node3", Addr: "localhost:8003"},
	}
}

func TestRingPrimaryIsDeterministic(t *testing.T) {
	r := NewRing(testNodes())

	for _, key := range []string{"foo", "bar", "baz", "long-key-name-123"} {
		first := r.Primary(key)
		second := r.Primary(key)
		if first != second {
			t.Fatalf("Primary(%q) not deterministic: %d != %d", key, first, second)
		}
		if first < 0 || first >= len(r.Nodes()) {
			t.Fatalf("Primary(%q) = %d out of range [0,%d)", key, first, len(r.Nodes()))
		}
	}
}

func TestRingReplicaIsNextNode(t *testing.T) {
	r := NewRing(testNodes())

	for primary := 0; primary < len(r.Nodes()); primary++ {
		replica := r.Replica(primary)
		want := (primary + 1) % len(r.Nodes())
		if replica != want {
			t.Fatalf("Replica(%d) = %d, want %d", primary, replica, want)
		}
		if replica == primary {
			t.Fatalf("Replica(%d) must differ from primary", primary)
		}
	}
}

func TestRingDistributesAcrossNodes(t *testing.T) {
	r := NewRing(testNodes())
	counts := make(map[int]int)

	for i := 0; i < 300; i++ {
		key := "key" + strconv.Itoa(i)
		counts[r.Primary(key)]++
	}

	if len(counts) != len(r.Nodes()) {
		t.Fatalf("expected keys to land on all %d nodes, got hits on %d nodes: %v", len(r.Nodes()), len(counts), counts)
	}
}

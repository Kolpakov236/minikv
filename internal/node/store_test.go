package node

import (
	"strconv"
	"sync"
	"testing"
)

func TestStorePutGetDelete(t *testing.T) {
	s := NewStore()

	if _, ok := s.Get("foo"); ok {
		t.Fatalf("expected missing key to return ok=false")
	}

	s.Put("foo", "bar")
	v, ok := s.Get("foo")
	if !ok || v != "bar" {
		t.Fatalf("got (%q, %v), want (%q, true)", v, ok, "bar")
	}

	s.Delete("foo")
	if _, ok := s.Get("foo"); ok {
		t.Fatalf("expected key to be gone after delete")
	}
}

func TestStoreConcurrentAccess(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := "key" + strconv.Itoa(i%10)
			s.Put(key, strconv.Itoa(i))
			s.Get(key)
		}(i)
	}
	wg.Wait()
}

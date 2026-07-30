package router

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// ErrKeyNotFound means the key genuinely doesn't exist (not a node failure).
var ErrKeyNotFound = errors.New("key not found")

// Proxy implements sharding + replication on top of a Ring and HealthChecker:
// writes go to the primary and its replica, reads prefer the primary and
// fall back to the replica when the primary is down or unreachable.
type Proxy struct {
	ring   *Ring
	health *HealthChecker
	client *http.Client
}

func NewProxy(ring *Ring, health *HealthChecker) *Proxy {
	return &Proxy{
		ring:   ring,
		health: health,
		client: &http.Client{Timeout: 3 * time.Second},
	}
}

// targets returns the primary node owning the key's shard and its replica.
func (p *Proxy) targets(key string) (primary, replica Node) {
	pi := p.ring.Primary(key)
	ri := p.ring.Replica(pi)
	nodes := p.ring.Nodes()
	return nodes[pi], nodes[ri]
}

func (p *Proxy) Put(key, value string) error {
	primary, replica := p.targets(key)

	errPrimary := p.writeTo(primary, key, value)
	errReplica := p.writeTo(replica, key, value)

	if errPrimary != nil {
		log.Printf("[proxy] PUT key=%q: primary %s failed: %v", key, primary.ID, errPrimary)
	}
	if errReplica != nil {
		log.Printf("[proxy] PUT key=%q: replica %s failed: %v", key, replica.ID, errReplica)
	}
	if errPrimary != nil && errReplica != nil {
		return fmt.Errorf("both primary (%s) and replica (%s) unreachable", primary.ID, replica.ID)
	}
	return nil
}

func (p *Proxy) Get(key string) (string, error) {
	primary, replica := p.targets(key)

	if p.health.IsUp(primary.ID) {
		v, err := p.readFrom(primary, key)
		switch {
		case err == nil:
			return v, nil
		case errors.Is(err, ErrKeyNotFound):
			return "", ErrKeyNotFound
		default:
			log.Printf("[proxy] GET key=%q: primary %s failed live (%v), falling back to replica %s", key, primary.ID, err, replica.ID)
		}
	} else {
		log.Printf("[proxy] GET key=%q: primary %s marked DOWN by health-check, routing to replica %s", key, primary.ID, replica.ID)
	}

	return p.readFrom(replica, key)
}

func (p *Proxy) Delete(key string) error {
	primary, replica := p.targets(key)

	errPrimary := p.deleteFrom(primary, key)
	errReplica := p.deleteFrom(replica, key)

	if errPrimary != nil {
		log.Printf("[proxy] DELETE key=%q: primary %s failed: %v", key, primary.ID, errPrimary)
	}
	if errReplica != nil {
		log.Printf("[proxy] DELETE key=%q: replica %s failed: %v", key, replica.ID, errReplica)
	}
	if errPrimary != nil && errReplica != nil {
		return fmt.Errorf("both primary (%s) and replica (%s) unreachable", primary.ID, replica.ID)
	}
	return nil
}

func (p *Proxy) writeTo(n Node, key, value string) error {
	req, err := http.NewRequest(http.MethodPut, "http://"+n.Addr+"/kv/"+key, strings.NewReader(value))
	if err != nil {
		return err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return nil
}

func (p *Proxy) readFrom(n Node, key string) (string, error) {
	resp, err := p.client.Get("http://" + n.Addr + "/kv/" + key)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", ErrKeyNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (p *Proxy) deleteFrom(n Node, key string) error {
	req, err := http.NewRequest(http.MethodDelete, "http://"+n.Addr+"/kv/"+key, nil)
	if err != nil {
		return err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return nil
}

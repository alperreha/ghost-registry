package relay

import (
	"context"
	"sync"
)

// Only the explicit loopback demo and unit tests use this ephemeral store.
// Both dev and prod deployments always use Cloud Firestore.
type demoStore struct {
	mu       sync.Mutex
	names    map[string]string
	sessions map[string]connection
}

func newDemoStore() *demoStore {
	return &demoStore{names: map[string]string{}, sessions: map[string]connection{}}
}
func (d *demoStore) Close() error { return nil }
func (d *demoStore) name(_ context.Context, uid string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.names[uid], nil
}
func (d *demoStore) register(_ context.Context, uid, name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for id, n := range d.names {
		if id == uid || n == name {
			return errTaken
		}
	}
	d.names[uid] = name
	return nil
}
func (d *demoStore) get(_ context.Context, name string) (connection, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sessions[name], nil
}
func (d *demoStore) change(_ context.Context, name string, apply mutation) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	next, err := apply(d.sessions[name])
	if err != nil {
		return err
	}
	if next.ID == "" {
		delete(d.sessions, name)
	} else {
		d.sessions[name] = next
	}
	return nil
}
func (d *demoStore) list(_ context.Context) ([]connection, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	result := []connection{}
	for _, c := range d.sessions {
		if c.live() {
			result = append(result, c)
		}
	}
	return result, nil
}

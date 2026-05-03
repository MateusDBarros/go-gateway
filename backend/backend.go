package backend

import "sync"

type Backend struct {
	URL   string
	alive bool
	mu    sync.RWMutex
}

func NewBackend(url string) *Backend {
	return &Backend{URL: url, alive: true}
}

func (b *Backend) SetAlive(alive bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.alive = alive
}

func (b *Backend) IsAlive() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.alive
}

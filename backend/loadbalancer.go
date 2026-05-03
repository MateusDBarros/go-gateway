package backend

import (
	"errors"
	"net/http"
	"sync"
	"time"
)

type ServerPool struct {
	backends []*Backend
	current  int
	mu       sync.Mutex
}

func NewServerPool() *ServerPool {
	return &ServerPool{
		backends: make([]*Backend, 0),
		current:  0,
	}
}

func (s *ServerPool) AddBackend(backend *Backend) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.backends = append(s.backends, backend)
}

func (s *ServerPool) GetNextPeer() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.backends) == 0 {
		return "", errors.New("no servers available")
	}
	for i := 0; i < len(s.backends); i++ {
		index := (s.current + i) % len(s.backends)
		b := s.backends[index]
		if b.IsAlive() {
			s.current = (index + 1) % len(s.backends)
			return b.URL, nil
		}
	}
	return "", errors.New("no servers available")
}

func (b *Backend) CheckStatus() {

	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + b.URL + "/health")
	if err != nil {
		b.SetAlive(false)
		return
	}
	resp.Body.Close()
	b.SetAlive(resp.StatusCode == 200)
}

func (s *ServerPool) HealthCheck() {
	for {
		for _, b := range s.backends {
			b.CheckStatus()
		}
		time.Sleep(5 * time.Second)
	}
}

// Package registry provides graceful shutdown management.
package registry

import (
	"sync"
)

// Closer is the interface for resources that can be closed.
type Closer interface {
	Close() error
}

// Pool manages resources for graceful shutdown.
type Pool struct {
	mu        sync.RWMutex
	resources []Closer
}

// New creates a new Pool.
func New() *Pool {
	return &Pool{}
}

// Register adds a resource to be closed during shutdown.
func (p *Pool) Register(r Closer) {
	p.mu.Lock()
	p.resources = append(p.resources, r)
	p.mu.Unlock()
}

// CloseAll closes all resources in reverse order.
func (p *Pool) CloseAll() error {
	p.mu.Lock()
	resources := p.resources
	p.resources = nil
	p.mu.Unlock()

	var err error
	for i := len(resources) - 1; i >= 0; i-- {
		r := resources[i]
		if r == nil {
			continue
		}
		if e := r.Close(); e != nil {
			err = e
		}
	}
	return err
}

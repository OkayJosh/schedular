package persistence

import (
	"sync"

	"github.com/okayjosh/schedular/internal/domain/connection"
	"github.com/okayjosh/schedular/internal/ports"
)

type MemoryConnectionRepository struct {
	mu    sync.RWMutex
	store map[string]connection.Connection
}

func NewMemoryConnectionRepository() *MemoryConnectionRepository {
	return &MemoryConnectionRepository{
		store: make(map[string]connection.Connection),
	}
}

func (r *MemoryConnectionRepository) Create(conn connection.Connection) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[conn.ID] = conn
	return nil
}

func (r *MemoryConnectionRepository) List() ([]connection.Connection, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]connection.Connection, 0, len(r.store))
	for _, c := range r.store {
		result = append(result, c)
	}
	return result, nil
}

func (r *MemoryConnectionRepository) FindByID(id string) (connection.Connection, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	conn, ok := r.store[id]
	return conn, ok, nil
}

func (r *MemoryConnectionRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.store, id)
	return nil
}

var _ ports.ConnectionRepository = (*MemoryConnectionRepository)(nil)

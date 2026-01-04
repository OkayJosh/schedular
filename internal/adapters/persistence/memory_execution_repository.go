package persistence

import (
	"errors"
	"sync"

	"github.com/okayjosh/schedular/internal/domain/execution"
	"github.com/okayjosh/schedular/internal/ports"
)

type MemoryExecutionRepository struct {
	mu    sync.RWMutex
	store map[string]execution.Execution
}

func NewMemoryExecutionRepository() *MemoryExecutionRepository {
	return &MemoryExecutionRepository{
		store: make(map[string]execution.Execution),
	}
}

func (r *MemoryExecutionRepository) Create(e execution.Execution) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[e.ID] = e
	return nil
}

func (r *MemoryExecutionRepository) FindByID(id string) (execution.Execution, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.store[id]
	return e, ok, nil
}

func (r *MemoryExecutionRepository) ListBySchedule(scheduleID string) ([]execution.Execution, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]execution.Execution, 0)
	for _, e := range r.store {
		if e.ScheduleID == scheduleID {
			result = append(result, e)
		}
	}
	return result, nil
}

func (r *MemoryExecutionRepository) Update(e execution.Execution) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.store[e.ID]; !ok {
		return errors.New("execution not found")
	}
	r.store[e.ID] = e
	return nil
}

var _ ports.ExecutionRepository = (*MemoryExecutionRepository)(nil)

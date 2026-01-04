package persistence

import (
	"errors"
	"sync"

	domainschedule "github.com/okayjosh/schedular/internal/domain/schedule"
	"github.com/okayjosh/schedular/internal/ports"
)

type MemoryScheduleRepository struct {
	mu    sync.RWMutex
	store map[string]domainschedule.Schedule
}

func NewMemoryScheduleRepository() *MemoryScheduleRepository {
	return &MemoryScheduleRepository{
		store: make(map[string]domainschedule.Schedule),
	}
}

func (r *MemoryScheduleRepository) Create(s domainschedule.Schedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[s.ID] = s
	return nil
}

func (r *MemoryScheduleRepository) List() ([]domainschedule.Schedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domainschedule.Schedule, 0, len(r.store))
	for _, s := range r.store {
		result = append(result, s)
	}
	return result, nil
}

func (r *MemoryScheduleRepository) FindByID(id string) (domainschedule.Schedule, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.store[id]
	return s, ok, nil
}

func (r *MemoryScheduleRepository) Update(s domainschedule.Schedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.store[s.ID]; !ok {
		return errors.New("schedule not found")
	}
	r.store[s.ID] = s
	return nil
}

var _ ports.ScheduleRepository = (*MemoryScheduleRepository)(nil)

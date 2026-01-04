package executionapp

import (
	"errors"
	"fmt"
	"time"

	"github.com/okayjosh/schedular/internal/application/connector"
	"github.com/okayjosh/schedular/internal/domain/execution"
	"github.com/okayjosh/schedular/internal/domain/schedule"
	"github.com/okayjosh/schedular/internal/ports"
)

func defaultExecutionIDGenerator(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

type ExecutionService struct {
	repo  ports.ExecutionRepository
	idGen connector.IDGenerator
}

func NewExecutionService(repo ports.ExecutionRepository, idGen connector.IDGenerator) *ExecutionService {
	if idGen == nil {
		idGen = defaultExecutionIDGenerator
	}
	return &ExecutionService{repo: repo, idGen: idGen}
}

var (
	ErrExecutionNotFound    = errors.New("execution not found")
	ErrCannotRetryExecution = errors.New("cannot retry execution")
)

func (s *ExecutionService) CreateForSchedule(sched schedule.Schedule) (execution.Execution, error) {
	now := time.Now().UTC()
	exec := execution.Execution{
		ID:             s.idGen("exe"),
		ScheduleID:     sched.ID,
		UserID:         sched.UserID,
		RunAt:          now,
		AttemptCount:   1,
		Status:         execution.StatusQueued,
		IdempotencyKey: fmt.Sprintf("%s:%s", sched.ID, now.Format(time.RFC3339)),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.Create(exec); err != nil {
		return execution.Execution{}, err
	}
	return exec, nil
}

func (s *ExecutionService) GetExecution(id string) (execution.Execution, bool, error) {
	return s.repo.FindByID(id)
}

func (s *ExecutionService) ListForSchedule(scheduleID string) ([]execution.Execution, error) {
	return s.repo.ListBySchedule(scheduleID)
}

func (s *ExecutionService) RetryExecution(id string) (execution.Execution, error) {
	exec, found, err := s.repo.FindByID(id)
	if err != nil {
		return execution.Execution{}, err
	}
	if !found {
		return execution.Execution{}, ErrExecutionNotFound
	}
	if exec.Status == execution.StatusSuccess || exec.Status == execution.StatusRunning {
		return execution.Execution{}, fmt.Errorf("%w: %s", ErrCannotRetryExecution, exec.Status)
	}

	exec.AttemptCount++
	exec.Status = execution.StatusQueued
	exec.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(exec); err != nil {
		return execution.Execution{}, err
	}
	return exec, nil
}

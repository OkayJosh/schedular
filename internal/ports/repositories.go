package ports

import (
	"github.com/okayjosh/schedular/internal/domain/connection"
	"github.com/okayjosh/schedular/internal/domain/execution"
	"github.com/okayjosh/schedular/internal/domain/schedule"
)

type ConnectionRepository interface {
	Create(connection.Connection) error
	List() ([]connection.Connection, error)
	FindByID(string) (connection.Connection, bool, error)
	Delete(string) error
}

type ScheduleRepository interface {
	Create(schedule.Schedule) error
	List() ([]schedule.Schedule, error)
	FindByID(string) (schedule.Schedule, bool, error)
	Update(schedule.Schedule) error
}

type ExecutionRepository interface {
	Create(execution.Execution) error
	FindByID(string) (execution.Execution, bool, error)
	ListBySchedule(string) ([]execution.Execution, error)
	Update(execution.Execution) error
}

package execution

import "time"

type Status string

const (
	StatusQueued   Status = "queued"
	StatusRunning  Status = "running"
	StatusSuccess  Status = "success"
	StatusFailed   Status = "failed"
	StatusCanceled Status = "canceled"
	StatusSkipped  Status = "skipped"
)

type Execution struct {
	ID                string         `json:"id"`
	ScheduleID        string         `json:"schedule_id"`
	UserID            string         `json:"user_id"`
	RunAt             time.Time      `json:"run_at"`
	AttemptCount      int            `json:"attempt_count"`
	Status            Status         `json:"status"`
	IdempotencyKey    string         `json:"idempotency_key"`
	ProviderKey       *string        `json:"provider_key,omitempty"`
	ProviderReference *string        `json:"provider_reference,omitempty"`
	AmountNGN         *int           `json:"amount_ngn,omitempty"`
	RequestSnapshot   map[string]any `json:"request_snapshot,omitempty"`
	ResponseSnapshot  map[string]any `json:"response_snapshot,omitempty"`
	ErrorCode         *string        `json:"error_code,omitempty"`
	ErrorMessage      *string        `json:"error_message,omitempty"`
	StartedAt         *time.Time     `json:"started_at,omitempty"`
	FinishedAt        *time.Time     `json:"finished_at,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

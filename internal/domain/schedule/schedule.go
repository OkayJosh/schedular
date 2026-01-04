package schedule

import (
	"time"

	"github.com/okayjosh/schedular/internal/domain/provider"
)

type Status string

const (
	StatusActive   Status = "active"
	StatusPaused   Status = "paused"
	StatusArchived Status = "archived"
)

type TriggerKind string

const (
	TriggerRRule    TriggerKind = "RRULE"
	TriggerInterval TriggerKind = "INTERVAL"
	TriggerOnce     TriggerKind = "ONCE"
)

type Trigger struct {
	Kind TriggerKind       `json:"kind"`
	Meta map[string]string `json:"meta"`
}

type RetryPolicy struct {
	Strategy         string `json:"strategy"`
	InitialDelaySecs int    `json:"initial_delay_seconds"`
	MaxDelaySecs     int    `json:"max_delay_seconds"`
	Jitter           bool   `json:"jitter"`
}

type NotifyChannels string

const (
	NotifyEmail NotifyChannels = "EMAIL"
	NotifySMS   NotifyChannels = "SMS"
	NotifyPush  NotifyChannels = "PUSH"
)

type Rules struct {
	MaxAttempts                int              `json:"max_attempts"`
	RetryPolicy                RetryPolicy      `json:"retry_policy"`
	StopAfterRuns              *int             `json:"stop_after_runs,omitempty"`
	PauseOnConsecutiveFailures *int             `json:"pause_on_consecutive_failures,omitempty"`
	Notify                     []NotifyChannels `json:"notify"`
}

type Schedule struct {
	ID           string                `json:"id"`
	UserID       string                `json:"user_id"`
	Name         string                `json:"name"`
	Type         provider.ScheduleType `json:"type"`
	Status       Status                `json:"status"`
	Timezone     string                `json:"timezone"`
	Trigger      Trigger               `json:"trigger"`
	Rules        Rules                 `json:"rules"`
	ConnectionID string                `json:"connection_id,omitempty"`
	Payload      map[string]any        `json:"payload"`
	NextRunAt    *time.Time            `json:"next_run_at,omitempty"`
	LastRunAt    *time.Time            `json:"last_run_at,omitempty"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

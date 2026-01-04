package executionapp

import (
	"testing"
	"time"

	"github.com/okayjosh/schedular/internal/adapters/persistence"
	"github.com/okayjosh/schedular/internal/domain/execution"
	"github.com/okayjosh/schedular/internal/domain/provider"
	domainschedule "github.com/okayjosh/schedular/internal/domain/schedule"
)

func TestExecutionServiceLifecycle(t *testing.T) {
	repo := persistence.NewMemoryExecutionRepository()
	svc := NewExecutionService(repo, func(prefix string) string { return "exe-test" })

	sched := domainschedule.Schedule{
		ID:        "sch-1",
		UserID:    "user-1",
		Name:      "Test",
		Type:      provider.ScheduleNewsDigest,
		Status:    domainschedule.StatusActive,
		Timezone:  "UTC",
		Trigger:   domainschedule.Trigger{Kind: domainschedule.TriggerOnce, Meta: map[string]string{"run_at": time.Now().Format(time.RFC3339)}},
		Rules:     domainschedule.Rules{MaxAttempts: 1, RetryPolicy: domainschedule.RetryPolicy{Strategy: "NONE", InitialDelaySecs: 0, MaxDelaySecs: 0, Jitter: false}, Notify: []domainschedule.NotifyChannels{domainschedule.NotifyEmail}},
		Payload:   map[string]any{"message": "hi"},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	exec, err := svc.CreateForSchedule(sched)
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	if exec.ID != "exe-test" {
		t.Fatalf("expected id exe-test, got %s", exec.ID)
	}

	stored, found, err := svc.GetExecution(exec.ID)
	if err != nil || !found {
		t.Fatalf("expected to find execution: %v", err)
	}
	if stored.AttemptCount != 1 {
		t.Fatalf("expected attempt 1, got %d", stored.AttemptCount)
	}

	if list, _ := svc.ListForSchedule("sch-1"); len(list) != 1 {
		t.Fatalf("expected 1 execution, got %d", len(list))
	}

	stored.Status = execution.StatusFailed
	stored.UpdatedAt = time.Now().UTC()
	if err := repo.Update(stored); err != nil {
		t.Fatalf("failed to update execution: %v", err)
	}

	retried, err := svc.RetryExecution(exec.ID)
	if err != nil {
		t.Fatalf("unexpected retry error: %v", err)
	}
	if retried.AttemptCount != 2 {
		t.Fatalf("expected attempt 2, got %d", retried.AttemptCount)
	}
	if retried.Status != execution.StatusQueued {
		t.Fatalf("expected queued, got %s", retried.Status)
	}
}

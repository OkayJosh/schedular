package scheduleapp

import (
	"testing"
	"time"

	"github.com/okayjosh/schedular/internal/adapters/persistence"
	"github.com/okayjosh/schedular/internal/domain/connection"
	"github.com/okayjosh/schedular/internal/domain/provider"
	domainschedule "github.com/okayjosh/schedular/internal/domain/schedule"
)

func buildScheduleCatalog() *provider.Catalog {
	return provider.NewCatalog([]provider.Provider{
		{
			Key:                "sms-provider",
			Category:           provider.CategorySMS,
			DisplayName:        "SMS Provider",
			RequiresConnection: true,
			ConnectionFields: []provider.ConnectionField{
				{Name: "api_key", Label: "API Key", Secret: true, Required: true},
			},
			SupportedScheduleTypes: []provider.ScheduleType{provider.ScheduleSMSMessage},
		},
		{
			Key:                    "news-provider",
			Category:               provider.CategoryNews,
			DisplayName:            "News Provider",
			RequiresConnection:     false,
			SupportedScheduleTypes: []provider.ScheduleType{provider.ScheduleNewsDigest},
		},
	})
}

func baseTrigger() domainschedule.Trigger {
	return domainschedule.Trigger{
		Kind: domainschedule.TriggerOnce,
		Meta: map[string]string{
			"run_at": time.Now().Add(time.Hour).Format(time.RFC3339),
		},
	}
}

func baseRules() domainschedule.Rules {
	return domainschedule.Rules{
		MaxAttempts: 1,
		RetryPolicy: domainschedule.RetryPolicy{
			Strategy:         "NONE",
			InitialDelaySecs: 0,
			MaxDelaySecs:     0,
			Jitter:           false,
		},
		Notify: []domainschedule.NotifyChannels{domainschedule.NotifyEmail},
	}
}

func TestCreateScheduleWithConnection(t *testing.T) {
	connRepo := persistence.NewMemoryConnectionRepository()
	schedRepo := persistence.NewMemoryScheduleRepository()
	catalog := buildScheduleCatalog()

	conn := connection.Connection{
		ID:          "con-sms",
		ProviderKey: "sms-provider",
		Name:        "SMS Key",
		Credentials: map[string]string{"api_key": "secret"},
		Status:      connection.StatusActive,
		CreatedAt:   time.Now().UTC(),
	}
	if err := connRepo.Create(conn); err != nil {
		t.Fatalf("failed to seed connection: %v", err)
	}

	svc := NewScheduleService(catalog, connRepo, schedRepo, func(prefix string) string {
		return "sch-test"
	})

	sched, err := svc.CreateSchedule(CreateScheduleRequest{
		UserID:       "user_1",
		Name:         "Weekly SMS",
		Type:         provider.ScheduleSMSMessage,
		Timezone:     "Africa/Lagos",
		Trigger:      baseTrigger(),
		Rules:        baseRules(),
		ConnectionID: conn.ID,
		Payload:      map[string]any{"message": "Hi", "to_phone": "+2348012345678"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sched.ID != "sch-test" {
		t.Fatalf("expected id %q, got %q", "sch-test", sched.ID)
	}
	if sched.ConnectionID != conn.ID {
		t.Fatalf("expected connection %q, got %q", conn.ID, sched.ConnectionID)
	}
}

func TestCreateScheduleWithoutConnectionFallback(t *testing.T) {
	connRepo := persistence.NewMemoryConnectionRepository()
	schedRepo := persistence.NewMemoryScheduleRepository()
	catalog := buildScheduleCatalog()

	svc := NewScheduleService(catalog, connRepo, schedRepo, func(prefix string) string {
		return "sch-test"
	})

	sched, err := svc.CreateSchedule(CreateScheduleRequest{
		UserID:   "user_2",
		Name:     "Daily Digest",
		Type:     provider.ScheduleNewsDigest,
		Timezone: "Africa/Lagos",
		Trigger:  baseTrigger(),
		Rules:    baseRules(),
		Payload:  map[string]any{"country": "NG"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sched.ID != "sch-test" {
		t.Fatalf("expected id %q, got %q", "sch-test", sched.ID)
	}
	if sched.ConnectionID != "" {
		t.Fatalf("expected empty connection id, got %q", sched.ConnectionID)
	}
}

func TestCreateScheduleMissingConnection(t *testing.T) {
	connRepo := persistence.NewMemoryConnectionRepository()
	schedRepo := persistence.NewMemoryScheduleRepository()
	catalog := buildScheduleCatalog()

	svc := NewScheduleService(catalog, connRepo, schedRepo, nil)

	_, err := svc.CreateSchedule(CreateScheduleRequest{
		UserID:       "user_3",
		Name:         "SMS Missing",
		Type:         provider.ScheduleSMSMessage,
		Timezone:     "Africa/Lagos",
		Trigger:      baseTrigger(),
		Rules:        baseRules(),
		ConnectionID: "does-not-exist",
		Payload:      map[string]any{"message": "Hello"},
	})
	if err == nil {
		t.Fatalf("expected error when connection missing, got nil")
	}
}

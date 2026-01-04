package connector

import (
	"testing"

	"github.com/okayjosh/schedular/internal/adapters/persistence"
	"github.com/okayjosh/schedular/internal/domain/provider"
)

func buildTestCatalog() *provider.Catalog {
	return provider.NewCatalog([]provider.Provider{
		{
			Key:                "test-sms",
			Category:           provider.CategorySMS,
			DisplayName:        "Test SMS",
			RequiresConnection: true,
			ConnectionFields: []provider.ConnectionField{
				{Name: "api_key", Label: "API Key", Secret: true, Required: true},
			},
			SupportedScheduleTypes: []provider.ScheduleType{provider.ScheduleSMSMessage},
		},
	})
}

func TestCreateConnectionSuccess(t *testing.T) {
	repo := persistence.NewMemoryConnectionRepository()
	svc := NewConnectorService(buildTestCatalog(), repo, func(prefix string) string {
		return "con-test"
	})

	conn, err := svc.CreateConnection(CreateConnectionRequest{
		ProviderKey: "test-sms",
		Name:        "Test key",
		Credentials: map[string]string{"api_key": "abc"},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if conn.ID != "con-test" {
		t.Fatalf("expected id %q, got %q", "con-test", conn.ID)
	}
	if conn.ProviderKey != "test-sms" {
		t.Fatalf("expected provider key %q, got %q", "test-sms", conn.ProviderKey)
	}
	if conn.Name != "Test key" {
		t.Fatalf("expected name %q, got %q", "Test key", conn.Name)
	}
}

func TestCreateConnectionMissingCredential(t *testing.T) {
	repo := persistence.NewMemoryConnectionRepository()
	svc := NewConnectorService(buildTestCatalog(), repo, func(prefix string) string {
		return "con-test"
	})

	_, err := svc.CreateConnection(CreateConnectionRequest{
		ProviderKey: "test-sms",
		Name:        "Test key",
		Credentials: map[string]string{},
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestCreateConnectionUnknownProvider(t *testing.T) {
	repo := persistence.NewMemoryConnectionRepository()
	svc := NewConnectorService(buildTestCatalog(), repo, nil)

	_, err := svc.CreateConnection(CreateConnectionRequest{
		ProviderKey: "missing",
		Name:        "Test key",
		Credentials: map[string]string{},
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

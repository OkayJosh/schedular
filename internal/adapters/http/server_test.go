package httpadapter

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/okayjosh/schedular/internal/adapters/persistence"
	"github.com/okayjosh/schedular/internal/application/auth"
	"github.com/okayjosh/schedular/internal/application/connector"
	executionapp "github.com/okayjosh/schedular/internal/application/execution"
	scheduleapp "github.com/okayjosh/schedular/internal/application/schedule"
	"github.com/okayjosh/schedular/internal/domain/provider"
	"github.com/okayjosh/schedular/internal/domain/user"
)

func setupTestServer(t *testing.T) *Server {
	t.Helper()
	gin.SetMode(gin.TestMode)

	catalog := provider.NewCatalog([]provider.Provider{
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

	connRepo := persistence.NewMemoryConnectionRepository()
	schedRepo := persistence.NewMemoryScheduleRepository()
	execRepo := persistence.NewMemoryExecutionRepository()

	connectorService := connector.NewConnectorService(catalog, connRepo, func(prefix string) string {
		return "con-test"
	})
	scheduleService := scheduleapp.NewScheduleService(catalog, connRepo, schedRepo, func(prefix string) string {
		return "sch-test"
	})
	executionService := executionapp.NewExecutionService(execRepo, func(prefix string) string {
		return "exe-test"
	})
	authService := auth.NewAuthService(user.User{
		ID:        "usr-test",
		Email:     "test@demo",
		FullName:  "Test User",
		Timezone:  "Africa/Lagos",
		CreatedAt: time.Now().UTC(),
	})

	specPath := filepath.Join("..", "..", "..", "schedular.yaml")
	return NewServer(connectorService, scheduleService, executionService, connRepo, authService, specPath)
}

func performJSONRequest(t *testing.T, router http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var body *bytes.Reader
	if payload != nil {
		buf, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(buf)
	} else {
		body = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestServerRoutes(t *testing.T) {
	server := setupTestServer(t)

	// Providers & auth routes
	rec := performJSONRequest(t, server.Router(), http.MethodGet, "/providers", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected providers 200, got %d", rec.Code)
	}

	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/me", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected me 200, got %d", rec.Code)
	}

	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/auth/google/start?state=abc", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected google start 200, got %d", rec.Code)
	}

	raw := map[string]any{"code": "c", "redirect_uri": "https://example.com"}
	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/auth/google/callback", raw)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected google callback 200, got %d", rec.Code)
	}

	// Connections
	connReq := map[string]any{"provider_key": "test-sms", "name": "Test", "credentials": map[string]string{"api_key": "key"}}
	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/connections", connReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected connection create 201, got %d", rec.Code)
	}
	var connResp map[string]any
	json.Unmarshal(rec.Body.Bytes(), &connResp)
	connID := connResp["id"].(string)

	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/connections", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected connections list 200, got %d", rec.Code)
	}
	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/connections/"+connID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected get connection 200, got %d", rec.Code)
	}

	// Schedules
	trigger := map[string]any{"kind": "ONCE", "meta": map[string]string{"run_at": time.Now().Add(time.Hour).Format(time.RFC3339)}}
	rules := map[string]any{"max_attempts": 1, "retry_policy": map[string]any{"strategy": "NONE", "initial_delay_seconds": 0, "max_delay_seconds": 0, "jitter": false}, "notify": []string{"EMAIL"}}
	schedReq := map[string]any{
		"user_id":       "user-1",
		"name":          "SMS job",
		"type":          "SMS_MESSAGE",
		"timezone":      "Africa/Lagos",
		"connection_id": connID,
		"trigger":       trigger,
		"rules":         rules,
		"payload":       map[string]any{"message": "hi", "to_phone": "+234"},
	}
	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/schedules", schedReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected schedule create 201, got %d", rec.Code)
	}
	var schedResp map[string]any
	json.Unmarshal(rec.Body.Bytes(), &schedResp)
	schedID := schedResp["id"].(string)

	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/schedules?status=active&type=SMS_MESSAGE", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected schedules list 200, got %d", rec.Code)
	}
	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/schedules/"+schedID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected schedule get 200, got %d", rec.Code)
	}

	update := map[string]any{"name": "Updated"}
	rec = performJSONRequest(t, server.Router(), http.MethodPatch, "/schedules/"+schedID, update)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected schedule patch 200, got %d", rec.Code)
	}

	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/schedules/"+schedID+"/pause", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected pause 200, got %d", rec.Code)
	}
	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/schedules/"+schedID+"/resume", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected resume 200, got %d", rec.Code)
	}
	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/schedules/"+schedID+"/pause", nil)
	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/schedules/"+schedID+"/resume", nil)

	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/schedules/"+schedID+"/executions", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected schedule executions 200, got %d", rec.Code)
	}

	execList := make(map[string]any)
	json.Unmarshal(rec.Body.Bytes(), &execList)
	items := execList["items"].([]any)
	exec := items[0].(map[string]any)
	execID := exec["id"].(string)

	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/executions/"+execID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected execution get 200, got %d", rec.Code)
	}

	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/executions/"+execID+"/retry", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected retry 200, got %d", rec.Code)
	}

	// Templates, news, webhook, swagger
	love := map[string]any{"partner_name": "Joy", "tone": "soft", "language": "en"}
	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/templates/love-message", love)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected love message 200, got %d", rec.Code)
	}

	news := map[string]any{"categories": []string{"business"}, "max_items": 2}
	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/news/digest/preview", news)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected news preview 200, got %d", rec.Code)
	}

	rec = performJSONRequest(t, server.Router(), http.MethodPost, "/webhooks/providers/test", map[string]any{"foo": "bar"})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected webhook 200, got %d", rec.Code)
	}

	rec = performJSONRequest(t, server.Router(), http.MethodGet, "/docs/swagger", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected swagger 200, got %d", rec.Code)
	}
}

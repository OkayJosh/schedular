package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/okayjosh/schedular/internal/adapters/http"
	"github.com/okayjosh/schedular/internal/adapters/persistence"
	"github.com/okayjosh/schedular/internal/adapters/registry"
	"github.com/okayjosh/schedular/internal/application/auth"
	"github.com/okayjosh/schedular/internal/application/connector"
	executionapp "github.com/okayjosh/schedular/internal/application/execution"
	scheduleapp "github.com/okayjosh/schedular/internal/application/schedule"
	"github.com/okayjosh/schedular/internal/domain/user"
)

func main() {
	catalog := registry.BuildCatalog()
	connRepo := persistence.NewMemoryConnectionRepository()
	schedRepo := persistence.NewMemoryScheduleRepository()
	execRepo := persistence.NewMemoryExecutionRepository()

	connectorService := connector.NewConnectorService(catalog, connRepo, nil)
	scheduleService := scheduleapp.NewScheduleService(catalog, connRepo, schedRepo, nil)
	executionService := executionapp.NewExecutionService(execRepo, nil)
	authService := auth.NewAuthService(user.User{
		ID:        "usr_default",
		Email:     "demo@noss.ng",
		FullName:  "Demo User",
		Timezone:  "Africa/Lagos",
		CreatedAt: time.Now().UTC(),
	})
	server := httpadapter.NewServer(connectorService, scheduleService, executionService, connRepo, authService, "schedular.yaml")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("starting server on :%s", port)
	if err := http.ListenAndServe(":"+port, server.Router()); err != nil {
		log.Fatal(err)
	}
}

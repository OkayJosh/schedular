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
	"github.com/okayjosh/schedular/internal/ports"
)

func main() {
	catalog := registry.BuildCatalog()
	var connectionRepo ports.ConnectionRepository
	var scheduleRepo ports.ScheduleRepository
	var executionRepo ports.ExecutionRepository
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		gormConnRepo, gormSchedRepo, gormExecRepo, closeDB, err := persistence.NewPostgresRepositories(dsn)
		if err != nil {
			log.Fatalf("failed to initialize postgres repositories: %v", err)
		}
		if closeDB != nil {
			defer func() {
				if err := closeDB(); err != nil {
					log.Printf("warning: failed to close database: %v", err)
				}
			}()
		}
		connectionRepo = gormConnRepo
		scheduleRepo = gormSchedRepo
		executionRepo = gormExecRepo
	} else {
		connectionRepo = persistence.NewMemoryConnectionRepository()
		scheduleRepo = persistence.NewMemoryScheduleRepository()
		executionRepo = persistence.NewMemoryExecutionRepository()
	}

	connectorService := connector.NewConnectorService(catalog, connectionRepo, nil)
	scheduleService := scheduleapp.NewScheduleService(catalog, connectionRepo, scheduleRepo, nil)
	executionService := executionapp.NewExecutionService(executionRepo, nil)
	authService := auth.NewAuthService(user.User{
		ID:        "usr_default",
		Email:     "demo@noss.ng",
		FullName:  "Demo User",
		Timezone:  "Africa/Lagos",
		CreatedAt: time.Now().UTC(),
	})
	server := httpadapter.NewServer(connectorService, scheduleService, executionService, connectionRepo, authService, "schedular.yaml")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("starting server on :%s", port)
	if err := http.ListenAndServe(":"+port, server.Router()); err != nil {
		log.Fatal(err)
	}
}

package connector

import (
	"errors"
	"fmt"
	"time"

	"github.com/okayjosh/schedular/internal/domain/connection"
	"github.com/okayjosh/schedular/internal/domain/provider"
	"github.com/okayjosh/schedular/internal/ports"
)

type IDGenerator func(prefix string) string

func defaultIDGenerator(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

type CreateConnectionRequest struct {
	ProviderKey string            `json:"provider_key"`
	Name        string            `json:"name"`
	Credentials map[string]string `json:"credentials"`
}

type Service struct {
	catalog *provider.Catalog
	repo    ports.ConnectionRepository
	idGen   IDGenerator
}

func NewConnectorService(catalog *provider.Catalog, repo ports.ConnectionRepository, idGen IDGenerator) *Service {
	if idGen == nil {
		idGen = defaultIDGenerator
	}
	return &Service{
		catalog: catalog,
		repo:    repo,
		idGen:   idGen,
	}
}

func (s *Service) Providers() []provider.Provider {
	return s.catalog.All()
}

func (s *Service) CreateConnection(req CreateConnectionRequest) (connection.Connection, error) {
	if req.ProviderKey == "" {
		return connection.Connection{}, errors.New("provider_key is required")
	}
	provider, ok := s.catalog.Find(req.ProviderKey)
	if !ok {
		return connection.Connection{}, fmt.Errorf("provider %s not found", req.ProviderKey)
	}

	if provider.RequiresConnection {
		for _, field := range provider.ConnectionFields {
			if field.Required {
				if _, exists := req.Credentials[field.Name]; !exists {
					return connection.Connection{}, fmt.Errorf("missing credential %s", field.Name)
				}
			}
		}
	}

	conn := connection.Connection{
		ID:          s.idGen("con"),
		ProviderKey: provider.Key,
		Name:        req.Name,
		Credentials: req.Credentials,
		Status:      connection.StatusActive,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.Create(conn); err != nil {
		return connection.Connection{}, err
	}

	return conn, nil
}

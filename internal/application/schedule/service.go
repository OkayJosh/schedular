package scheduleapp

import (
	"errors"
	"fmt"
	"time"

	"github.com/okayjosh/schedular/internal/application/connector"
	"github.com/okayjosh/schedular/internal/domain/connection"
	"github.com/okayjosh/schedular/internal/domain/provider"
	domainschedule "github.com/okayjosh/schedular/internal/domain/schedule"
	"github.com/okayjosh/schedular/internal/ports"
)

var (
	ErrScheduleNotFound = errors.New("schedule not found")
)

type ScheduleService struct {
	catalog   *provider.Catalog
	connRepo  ports.ConnectionRepository
	schedRepo ports.ScheduleRepository
	idGen     connector.IDGenerator
}

type CreateScheduleRequest struct {
	UserID       string                 `json:"user_id"`
	Name         string                 `json:"name"`
	Type         provider.ScheduleType  `json:"type"`
	Timezone     string                 `json:"timezone"`
	Trigger      domainschedule.Trigger `json:"trigger"`
	Rules        domainschedule.Rules   `json:"rules"`
	ConnectionID string                 `json:"connection_id,omitempty"`
	Payload      map[string]any         `json:"payload"`
}

type SchedulePatchRequest struct {
	Name         *string                 `json:"name"`
	Trigger      *domainschedule.Trigger `json:"trigger"`
	Rules        *domainschedule.Rules   `json:"rules"`
	ConnectionID *string                 `json:"connection_id"`
	Payload      *map[string]any         `json:"payload"`
}

func NewScheduleService(catalog *provider.Catalog, connRepo ports.ConnectionRepository, schedRepo ports.ScheduleRepository, idGen connector.IDGenerator) *ScheduleService {
	if idGen == nil {
		idGen = func(prefix string) string { return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano()) }
	}

	return &ScheduleService{
		catalog:   catalog,
		connRepo:  connRepo,
		schedRepo: schedRepo,
		idGen:     idGen,
	}
}

func (s *ScheduleService) CreateSchedule(req CreateScheduleRequest) (domainschedule.Schedule, error) {
	if req.Name == "" {
		return domainschedule.Schedule{}, errors.New("name is required")
	}
	if req.Type == "" {
		return domainschedule.Schedule{}, errors.New("type is required")
	}
	if len(req.Payload) == 0 {
		return domainschedule.Schedule{}, errors.New("payload is required")
	}

	connectionRef, err := s.validateConnection(req.ConnectionID, req.Type)
	if err != nil {
		return domainschedule.Schedule{}, err
	}

	now := time.Now().UTC()
	sched := domainschedule.Schedule{
		ID:           s.idGen("sch"),
		UserID:       req.UserID,
		Name:         req.Name,
		Type:         req.Type,
		Status:       domainschedule.StatusActive,
		Timezone:     req.Timezone,
		Trigger:      req.Trigger,
		Rules:        req.Rules,
		ConnectionID: connectionRef.ID,
		Payload:      req.Payload,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.schedRepo.Create(sched); err != nil {
		return domainschedule.Schedule{}, err
	}

	return sched, nil
}

func (s *ScheduleService) ListSchedules() ([]domainschedule.Schedule, error) {
	return s.schedRepo.List()
}

func (s *ScheduleService) GetSchedule(id string) (domainschedule.Schedule, bool, error) {
	return s.schedRepo.FindByID(id)
}

func (s *ScheduleService) UpdateSchedule(id string, patch SchedulePatchRequest) (domainschedule.Schedule, error) {
	sched, found, err := s.schedRepo.FindByID(id)
	if err != nil {
		return domainschedule.Schedule{}, err
	}
	if !found {
		return domainschedule.Schedule{}, ErrScheduleNotFound
	}

	if patch.Name != nil {
		if *patch.Name == "" {
			return domainschedule.Schedule{}, errors.New("name cannot be empty")
		}
		sched.Name = *patch.Name
	}
	if patch.Trigger != nil {
		sched.Trigger = *patch.Trigger
	}
	if patch.Rules != nil {
		sched.Rules = *patch.Rules
	}
	if patch.Payload != nil {
		if len(*patch.Payload) == 0 {
			return domainschedule.Schedule{}, errors.New("payload cannot be empty")
		}
		sched.Payload = *patch.Payload
	}
	if patch.ConnectionID != nil {
		connectionID := *patch.ConnectionID
		if connectionID == "" {
			if !s.catalog.SupportsScheduleTypeWithoutConnection(sched.Type) {
				return domainschedule.Schedule{}, fmt.Errorf("schedule type %s requires an active connection", sched.Type)
			}
			sched.ConnectionID = ""
		} else {
			conn, err := s.validateConnection(connectionID, sched.Type)
			if err != nil {
				return domainschedule.Schedule{}, err
			}
			sched.ConnectionID = conn.ID
		}
	}

	sched.UpdatedAt = time.Now().UTC()
	if err := s.schedRepo.Update(sched); err != nil {
		return domainschedule.Schedule{}, err
	}
	return sched, nil
}

func (s *ScheduleService) SetStatus(id string, status domainschedule.Status) (domainschedule.Schedule, error) {
	sched, found, err := s.schedRepo.FindByID(id)
	if err != nil {
		return domainschedule.Schedule{}, err
	}
	if !found {
		return domainschedule.Schedule{}, ErrScheduleNotFound
	}

	sched.Status = status
	sched.UpdatedAt = time.Now().UTC()
	if err := s.schedRepo.Update(sched); err != nil {
		return domainschedule.Schedule{}, err
	}
	return sched, nil
}

func (s *ScheduleService) validateConnection(connectionID string, scheduleType provider.ScheduleType) (connection.Connection, error) {
	if connectionID == "" {
		if !s.catalog.SupportsScheduleTypeWithoutConnection(scheduleType) {
			return connection.Connection{}, fmt.Errorf("schedule type %s requires an active connection", scheduleType)
		}
		return connection.Connection{}, nil
	}

	conn, found, err := s.connRepo.FindByID(connectionID)
	if err != nil {
		return connection.Connection{}, err
	}
	if !found {
		return connection.Connection{}, fmt.Errorf("connection %s not found", connectionID)
	}
	if conn.Status != connection.StatusActive {
		return connection.Connection{}, fmt.Errorf("connection %s is not active", conn.ID)
	}

	providerDef, ok := s.catalog.Find(conn.ProviderKey)
	if !ok {
		return connection.Connection{}, fmt.Errorf("provider %s not available", conn.ProviderKey)
	}
	if !supportsScheduleType(providerDef.SupportedScheduleTypes, scheduleType) {
		return connection.Connection{}, fmt.Errorf("provider %s does not support %s", providerDef.Key, scheduleType)
	}

	return conn, nil
}

func supportsScheduleType(supported []provider.ScheduleType, candidate provider.ScheduleType) bool {
	for _, t := range supported {
		if t == candidate {
			return true
		}
	}
	return false
}

package persistence

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/okayjosh/schedular/internal/domain/connection"
	"github.com/okayjosh/schedular/internal/domain/execution"
	"github.com/okayjosh/schedular/internal/domain/provider"
	domainschedule "github.com/okayjosh/schedular/internal/domain/schedule"
	"github.com/okayjosh/schedular/internal/ports"
)

type ConnectionModel struct {
	ID             string         `gorm:"primaryKey;size:64"`
	ProviderKey    string         `gorm:"size:64"`
	Name           string         `gorm:"size:255"`
	Credentials    datatypes.JSON `gorm:"type:jsonb"`
	Status         string         `gorm:"size:32"`
	CreatedAt      time.Time
	LastVerifiedAt *time.Time
}

func (ConnectionModel) TableName() string {
	return "connections"
}

type ScheduleModel struct {
	ID           string         `gorm:"primaryKey;size:64"`
	UserID       string         `gorm:"size:64"`
	Name         string         `gorm:"size:255"`
	Type         string         `gorm:"size:64"`
	Status       string         `gorm:"size:32"`
	Timezone     string         `gorm:"size:64"`
	Trigger      datatypes.JSON `gorm:"type:jsonb"`
	Rules        datatypes.JSON `gorm:"type:jsonb"`
	ConnectionID string         `gorm:"size:64"`
	Payload      datatypes.JSON `gorm:"type:jsonb"`
	NextRunAt    *time.Time
	LastRunAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (ScheduleModel) TableName() string {
	return "schedules"
}

type ExecutionModel struct {
	ID                string `gorm:"primaryKey;size:64"`
	ScheduleID        string `gorm:"size:64"`
	UserID            string `gorm:"size:64"`
	RunAt             time.Time
	AttemptCount      int
	Status            string  `gorm:"size:32"`
	IdempotencyKey    string  `gorm:"size:128"`
	ProviderKey       *string `gorm:"size:64"`
	ProviderReference *string `gorm:"size:128"`
	AmountNGN         *int
	RequestSnapshot   datatypes.JSON `gorm:"type:jsonb"`
	ResponseSnapshot  datatypes.JSON `gorm:"type:jsonb"`
	ErrorCode         *string        `gorm:"size:64"`
	ErrorMessage      *string        `gorm:"size:255"`
	StartedAt         *time.Time
	FinishedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (ExecutionModel) TableName() string {
	return "executions"
}

func encodeJSON(value any) (datatypes.JSON, error) {
	if value == nil {
		return datatypes.JSON([]byte("null")), nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return datatypes.JSON(data), nil
}

func decodeJSON(data datatypes.JSON, target any) error {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	return json.Unmarshal([]byte(data), target)
}

func connectionModelFromDomain(conn connection.Connection) (ConnectionModel, error) {
	credentials, err := encodeJSON(conn.Credentials)
	if err != nil {
		return ConnectionModel{}, err
	}
	return ConnectionModel{
		ID:             conn.ID,
		ProviderKey:    conn.ProviderKey,
		Name:           conn.Name,
		Credentials:    credentials,
		Status:         string(conn.Status),
		CreatedAt:      conn.CreatedAt,
		LastVerifiedAt: conn.LastVerifiedAt,
	}, nil
}

func connectionDomainFromModel(model ConnectionModel) (connection.Connection, error) {
	var credentials map[string]string
	if err := decodeJSON(model.Credentials, &credentials); err != nil {
		return connection.Connection{}, err
	}
	if credentials == nil {
		credentials = map[string]string{}
	}
	return connection.Connection{
		ID:             model.ID,
		ProviderKey:    model.ProviderKey,
		Name:           model.Name,
		Credentials:    credentials,
		Status:         connection.Status(model.Status),
		CreatedAt:      model.CreatedAt,
		LastVerifiedAt: model.LastVerifiedAt,
	}, nil
}

func scheduleModelFromDomain(s domainschedule.Schedule) (ScheduleModel, error) {
	trigger, err := encodeJSON(s.Trigger)
	if err != nil {
		return ScheduleModel{}, err
	}
	rules, err := encodeJSON(s.Rules)
	if err != nil {
		return ScheduleModel{}, err
	}
	payload, err := encodeJSON(s.Payload)
	if err != nil {
		return ScheduleModel{}, err
	}
	return ScheduleModel{
		ID:           s.ID,
		UserID:       s.UserID,
		Name:         s.Name,
		Type:         string(s.Type),
		Status:       string(s.Status),
		Timezone:     s.Timezone,
		Trigger:      trigger,
		Rules:        rules,
		ConnectionID: s.ConnectionID,
		Payload:      payload,
		NextRunAt:    s.NextRunAt,
		LastRunAt:    s.LastRunAt,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}, nil
}

func scheduleDomainFromModel(model ScheduleModel) (domainschedule.Schedule, error) {
	var trigger domainschedule.Trigger
	if err := decodeJSON(model.Trigger, &trigger); err != nil {
		return domainschedule.Schedule{}, err
	}
	var rules domainschedule.Rules
	if err := decodeJSON(model.Rules, &rules); err != nil {
		return domainschedule.Schedule{}, err
	}
	var payload map[string]any
	if err := decodeJSON(model.Payload, &payload); err != nil {
		return domainschedule.Schedule{}, err
	}
	if payload == nil {
		payload = map[string]any{}
	}
	return domainschedule.Schedule{
		ID:           model.ID,
		UserID:       model.UserID,
		Name:         model.Name,
		Type:         provider.ScheduleType(model.Type),
		Status:       domainschedule.Status(model.Status),
		Timezone:     model.Timezone,
		Trigger:      trigger,
		Rules:        rules,
		ConnectionID: model.ConnectionID,
		Payload:      payload,
		NextRunAt:    model.NextRunAt,
		LastRunAt:    model.LastRunAt,
		CreatedAt:    model.CreatedAt,
		UpdatedAt:    model.UpdatedAt,
	}, nil
}

func executionModelFromDomain(e execution.Execution) (ExecutionModel, error) {
	requestSnapshot, err := encodeJSON(e.RequestSnapshot)
	if err != nil {
		return ExecutionModel{}, err
	}
	responseSnapshot, err := encodeJSON(e.ResponseSnapshot)
	if err != nil {
		return ExecutionModel{}, err
	}
	return ExecutionModel{
		ID:                e.ID,
		ScheduleID:        e.ScheduleID,
		UserID:            e.UserID,
		RunAt:             e.RunAt,
		AttemptCount:      e.AttemptCount,
		Status:            string(e.Status),
		IdempotencyKey:    e.IdempotencyKey,
		ProviderKey:       e.ProviderKey,
		ProviderReference: e.ProviderReference,
		AmountNGN:         e.AmountNGN,
		RequestSnapshot:   requestSnapshot,
		ResponseSnapshot:  responseSnapshot,
		ErrorCode:         e.ErrorCode,
		ErrorMessage:      e.ErrorMessage,
		StartedAt:         e.StartedAt,
		FinishedAt:        e.FinishedAt,
		CreatedAt:         e.CreatedAt,
		UpdatedAt:         e.UpdatedAt,
	}, nil
}

func executionDomainFromModel(model ExecutionModel) (execution.Execution, error) {
	var requestSnapshot map[string]any
	if err := decodeJSON(model.RequestSnapshot, &requestSnapshot); err != nil {
		return execution.Execution{}, err
	}
	var responseSnapshot map[string]any
	if err := decodeJSON(model.ResponseSnapshot, &responseSnapshot); err != nil {
		return execution.Execution{}, err
	}
	return execution.Execution{
		ID:                model.ID,
		ScheduleID:        model.ScheduleID,
		UserID:            model.UserID,
		RunAt:             model.RunAt,
		AttemptCount:      model.AttemptCount,
		Status:            execution.Status(model.Status),
		IdempotencyKey:    model.IdempotencyKey,
		ProviderKey:       model.ProviderKey,
		ProviderReference: model.ProviderReference,
		AmountNGN:         model.AmountNGN,
		RequestSnapshot:   requestSnapshot,
		ResponseSnapshot:  responseSnapshot,
		ErrorCode:         model.ErrorCode,
		ErrorMessage:      model.ErrorMessage,
		StartedAt:         model.StartedAt,
		FinishedAt:        model.FinishedAt,
		CreatedAt:         model.CreatedAt,
		UpdatedAt:         model.UpdatedAt,
	}, nil
}

type GormConnectionRepository struct {
	db *gorm.DB
}

func NewGormConnectionRepository(db *gorm.DB) *GormConnectionRepository {
	return &GormConnectionRepository{db: db}
}

func (r *GormConnectionRepository) Create(conn connection.Connection) error {
	model, err := connectionModelFromDomain(conn)
	if err != nil {
		return err
	}
	return r.db.Create(&model).Error
}

func (r *GormConnectionRepository) List() ([]connection.Connection, error) {
	var models []ConnectionModel
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]connection.Connection, 0, len(models))
	for _, model := range models {
		item, err := connectionDomainFromModel(model)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *GormConnectionRepository) FindByID(id string) (connection.Connection, bool, error) {
	var model ConnectionModel
	if err := r.db.First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return connection.Connection{}, false, nil
		}
		return connection.Connection{}, false, err
	}
	item, err := connectionDomainFromModel(model)
	if err != nil {
		return connection.Connection{}, false, err
	}
	return item, true, nil
}

func (r *GormConnectionRepository) Delete(id string) error {
	return r.db.Delete(&ConnectionModel{}, "id = ?", id).Error
}

var _ ports.ConnectionRepository = (*GormConnectionRepository)(nil)

type GormScheduleRepository struct {
	db *gorm.DB
}

func NewGormScheduleRepository(db *gorm.DB) *GormScheduleRepository {
	return &GormScheduleRepository{db: db}
}

func (r *GormScheduleRepository) Create(s domainschedule.Schedule) error {
	model, err := scheduleModelFromDomain(s)
	if err != nil {
		return err
	}
	return r.db.Create(&model).Error
}

func (r *GormScheduleRepository) List() ([]domainschedule.Schedule, error) {
	var models []ScheduleModel
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domainschedule.Schedule, 0, len(models))
	for _, model := range models {
		item, err := scheduleDomainFromModel(model)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *GormScheduleRepository) FindByID(id string) (domainschedule.Schedule, bool, error) {
	var model ScheduleModel
	if err := r.db.First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainschedule.Schedule{}, false, nil
		}
		return domainschedule.Schedule{}, false, err
	}
	item, err := scheduleDomainFromModel(model)
	if err != nil {
		return domainschedule.Schedule{}, false, err
	}
	return item, true, nil
}

func (r *GormScheduleRepository) Update(s domainschedule.Schedule) error {
	model, err := scheduleModelFromDomain(s)
	if err != nil {
		return err
	}
	return r.db.Model(&ScheduleModel{}).Where("id = ?", model.ID).Select("*").Updates(model).Error
}

var _ ports.ScheduleRepository = (*GormScheduleRepository)(nil)

type GormExecutionRepository struct {
	db *gorm.DB
}

func NewGormExecutionRepository(db *gorm.DB) *GormExecutionRepository {
	return &GormExecutionRepository{db: db}
}

func (r *GormExecutionRepository) Create(e execution.Execution) error {
	model, err := executionModelFromDomain(e)
	if err != nil {
		return err
	}
	return r.db.Create(&model).Error
}

func (r *GormExecutionRepository) FindByID(id string) (execution.Execution, bool, error) {
	var model ExecutionModel
	if err := r.db.First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return execution.Execution{}, false, nil
		}
		return execution.Execution{}, false, err
	}
	item, err := executionDomainFromModel(model)
	if err != nil {
		return execution.Execution{}, false, err
	}
	return item, true, nil
}

func (r *GormExecutionRepository) ListBySchedule(scheduleID string) ([]execution.Execution, error) {
	var models []ExecutionModel
	if err := r.db.Where("schedule_id = ?", scheduleID).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]execution.Execution, 0, len(models))
	for _, model := range models {
		item, err := executionDomainFromModel(model)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *GormExecutionRepository) Update(e execution.Execution) error {
	model, err := executionModelFromDomain(e)
	if err != nil {
		return err
	}
	return r.db.Model(&ExecutionModel{}).Where("id = ?", model.ID).Select("*").Updates(model).Error
}

var _ ports.ExecutionRepository = (*GormExecutionRepository)(nil)

func NewPostgresRepositories(dsn string) (*GormConnectionRepository, *GormScheduleRepository, *GormExecutionRepository, func() error, error) {
	if dsn == "" {
		return nil, nil, nil, nil, errors.New("database DSN is required")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("open postgres: %w", err)
	}
	closeFn := func() error {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return NewGormConnectionRepository(db), NewGormScheduleRepository(db), NewGormExecutionRepository(db), closeFn, nil
}

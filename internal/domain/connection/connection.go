package connection

import "time"

type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusDisabled Status = "DISABLED"
)

type Connection struct {
	ID             string            `json:"id"`
	ProviderKey    string            `json:"provider_key"`
	Name           string            `json:"name"`
	Credentials    map[string]string `json:"credentials"`
	Status         Status            `json:"status"`
	CreatedAt      time.Time         `json:"created_at"`
	LastVerifiedAt *time.Time        `json:"last_verified_at,omitempty"`
}

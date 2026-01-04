package auth

import (
	"fmt"
	"time"

	"github.com/okayjosh/schedular/internal/domain/user"
)

const defaultTokenTTLSeconds = 3600

type AuthService struct {
	user user.User
}

type AuthTokenResponse struct {
	AccessToken      string    `json:"access_token"`
	TokenType        string    `json:"token_type"`
	ExpiresInSeconds int       `json:"expires_in_seconds"`
	User             user.User `json:"user"`
}

func NewAuthService(u user.User) *AuthService {
	return &AuthService{user: u}
}

func (s *AuthService) Profile() user.User {
	return s.user
}

func (s *AuthService) TokenResponse() AuthTokenResponse {
	return AuthTokenResponse{
		AccessToken:      fmt.Sprintf("token_%d", time.Now().UnixNano()),
		TokenType:        "Bearer",
		ExpiresInSeconds: defaultTokenTTLSeconds,
		User:             s.user,
	}
}

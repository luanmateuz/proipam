package ports

import (
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type TokenClaims struct {
	Type           entity.TokenType
	Subject        string
	ID             string
	SessionVersion int
	IssuedAt       time.Time
	ExpiresAt      *time.Time
}

type TokenService interface {
	// IssueSession creates a session token that expires after ttl
	IssueSession(subject string, sessionVersion int, ttl time.Duration) (token string, expiresAt time.Time, err error)

	// IssueAPI creates an API token with the given id, which never expires
	IssueAPI(subject, id string) (string, error)

	// Parse checks the signature and the expiry of a token and returns its claims
	// Returns UnauthorizedError for any invalid token
	Parse(token string) (*TokenClaims, error)
}

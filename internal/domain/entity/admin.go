package entity

import (
	"time"

	"github.com/luanmateuz/proipam/pkg/errors"
)

const DefaultPassword = "proipam"

const (
	minPasswordBytes = 8
	maxPasswordBytes = 72
)

type TokenType string

const (
	TokenSession TokenType = "session"
	TokenAPI     TokenType = "api"
)

// Actor is the administrator behind an authenticated request.
type Actor struct {
	Username  string
	TokenType TokenType
}

// Admin holds authentication state of single administrator.
// Username is not stored, its always come from config file.
type Admin struct {
	PasswordHash      string
	DefaultPassword   bool
	SessionVersion    int
	APITokenID        string
	APITokenCreatedAt *time.Time
	SigningKey        []byte
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// NewAdmin creates a administrator with its first password.
func NewAdmin(passwordHash string, defaultPassword bool, signingKey []byte) *Admin {
	now := time.Now()

	return &Admin{
		PasswordHash:    passwordHash,
		DefaultPassword: defaultPassword,
		SessionVersion:  1,
		SigningKey:      signingKey,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

// ValidatePassword checks the length of password.
func ValidatePassword(password string) error {
	if len(password) < minPasswordBytes {
		return errors.NewValidationError("password", "password must be at least 8 characters")
	}
	if len(password) > maxPasswordBytes {
		return errors.NewValidationError("password", "password must not exceed 72 characters")
	}

	return nil
}

// SetPassword replaces the password and revokes every session token.
func (a *Admin) SetPassword(passwordHash string, defaultPassword bool) {
	a.PasswordHash = passwordHash
	a.DefaultPassword = defaultPassword
	a.SessionVersion++
	a.UpdatedAt = time.Now()
}

// IsActiveSession reports whether a session token with this version is still valid.
func (a *Admin) IsActiveSession(version int) bool {
	return version == a.SessionVersion
}

// EnableAPIToken makes id the only valid API Token, revoking the previous one.
func (a *Admin) EnableAPIToken(id string) {
	now := time.Now()

	a.APITokenID = id
	a.APITokenCreatedAt = &now
	a.UpdatedAt = now
}

// DisableAPIToken revokes the API Token.
func (a *Admin) DisableAPIToken() {
	a.APITokenID = ""
	a.APITokenCreatedAt = nil
	a.UpdatedAt = time.Now()
}

// HasAPIToken reports whether an API Token is active.
func (a *Admin) HasAPIToken() bool {
	return a.APITokenID != ""
}

// IsActiveAPIToken reports whether id is the active API token.
func (a *Admin) IsActiveAPIToken(id string) bool {
	return a.HasAPIToken() && id == a.APITokenID
}

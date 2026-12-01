package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	domainErrors "github.com/luanmateuz/proipam/pkg/errors"
)

const MinKeySize = 32

const sessionIDBytes = 16

type claims struct {
	Type    entity.TokenType `json:"typ"`
	Version int              `json:"ver,omitempty"`
	jwtlib.RegisteredClaims
}

type Service struct {
	key []byte
	now func() time.Time
}

var _ ports.TokenService = (*Service)(nil)

// New returns a token service that signs with key.
func New(key []byte) (*Service, error) {
	if len(key) < MinKeySize {
		return nil, fmt.Errorf("jwt: the signing key must have at least %d bytes", MinKeySize)
	}

	return &Service{key: key, now: time.Now}, nil
}

func (s *Service) IssueSession(subject string, sessionVersion int, ttl time.Duration) (string, time.Time, error) {
	id, err := randomID()
	if err != nil {
		return "", time.Time{}, err
	}

	now := s.now()
	expiresAt := now.Add(ttl)

	token, err := s.sign(claims{
		Type:      entity.TokenSession,
		Version:   sessionVersion,
		Subject:   subject,
		ID:        id,
		IssuedAt:  jwtlib.NewNumericDate(now),
		ExpiresAt: jwtlib.NewNumericDate(expiresAt),
	})
	if err != nil {
		return "", time.Time{}, err
	}

	return token, expiresAt, nil
}

func (s *Service) IssueAPI(subject, id string) (string, error) {
	if id == "" {
		return "", errors.New("jwt: the API token id must not be empty")
	}

	return s.sign(claims{
		Type:     entity.TokenAPI,
		Subject:  subject,
		ID:       id,
		IssuedAt: jwtlib.NewNumericDate(s.now()),
	})
}

func (s *Service) Parse(token string) (*ports.TokenClaims, error) {
	parsed := &claims{}

	_, err := jwtlib.ParseWithClaims(token, parsed,
		func(t *jwtlib.Token) (any, error) { return s.key, nil },
		jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}),
		jwtlib.WithTimeFunc(s.now),
	)
	if err != nil {
		if errors.Is(err, jwtlib.ErrTokenExpired) {
			return nil, domainErrors.NewUnauthorizedError("token expired")
		}

		return nil, domainErrors.NewUnauthorizedError("invalid token")
	}

	if parsed.Subject == "" || parsed.ID == "" {
		return nil, domainErrors.NewUnauthorizedError("invalid token")
	}

	result := &ports.TokenClaims{
		Type:    parsed.Type,
		Subject: parsed.Subject,
		ID:      parsed.ID,
	}

	if parsed.IssuedAt != nil {
		result.IssuedAt = parsed.IssuedAt.Time
	}

	switch parsed.Type {
	case entity.TokenSession:
		// session token must be expires
		if parsed.ExpiresAt == nil {
			return nil, domainErrors.NewUnauthorizedError("invalid token")
		}

		expiresAt := parsed.ExpiresAt.Time
		result.ExpiresAt = &expiresAt
		result.SessionVersion = parsed.Version
	case entity.TokenAPI:
		// token api never expires
	default:
		return nil, domainErrors.NewUnauthorizedError("invalid token")
	}

	return result, nil
}

func (s *Service) sign(payload claims) (string, error) {
	token, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, payload).SignedString(s.key)
	if err != nil {
		return "", fmt.Errorf("jwt: signing the token: %w", err)
	}

	return token, nil
}

func randomID() (string, error) {
	buffer := make([]byte, sessionIDBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("jwt: generating the token id: %w", err)
	}

	return hex.EncodeToString(buffer), nil
}

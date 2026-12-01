package auth

import (
	"bytes"
	"strings"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/pkg/errors"
)

var testKey = bytes.Repeat([]byte("k"), MinKeySize)

func newTestService(t *testing.T) *Service {
	t.Helper()

	service, err := New(testKey)
	require.NoError(t, err)

	return service
}

func requireUnauthorized(t *testing.T, err error, message string) {
	t.Helper()

	unauthorized := &errors.UnauthorizedError{}
	require.ErrorAs(t, err, &unauthorized)
	require.Equal(t, message, unauthorized.Message)
}

func forge(t *testing.T, method jwtlib.SigningMethod, payload jwtlib.Claims, key any) string {
	t.Helper()

	token, err := jwtlib.NewWithClaims(method, payload).SignedString(key)
	require.NoError(t, err)

	return token
}

func TestNew_RejectsShortKeys(t *testing.T) {
	service, err := New(make([]byte, 1))

	require.Error(t, err)
	require.Nil(t, service)
}

func TestSessionToken(t *testing.T) {
	service := newTestService(t)

	token, expiresAt, err := service.IssueSession("admin", 3, time.Hour)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().Add(time.Hour), expiresAt, time.Second)

	claims, err := service.Parse(token)
	require.NoError(t, err)

	require.Equal(t, entity.TokenSession, claims.Type)
	require.Equal(t, "admin", claims.Subject)
	require.Equal(t, 3, claims.SessionVersion)
	require.NotEmpty(t, claims.ID)
	require.NotNil(t, claims.ExpiresAt)
	require.WithinDuration(t, expiresAt, *claims.ExpiresAt, time.Second)
	require.WithinDuration(t, time.Now(), claims.IssuedAt, time.Second)

	other, _, err := service.IssueSession("admin", 3, time.Hour)
	require.NoError(t, err)

	otherClaims, err := service.Parse(other)
	require.NoError(t, err)
	require.NotEqual(t, claims.ID, otherClaims.ID, "every session gets its own id")
}

func TestTokenSession_Expires(t *testing.T) {
	service := newTestService(t)

	token, _, err := service.IssueSession("admin", 1, time.Minute)
	require.NoError(t, err)

	service.now = func() time.Time { return time.Now().Add(2 * time.Minute) }

	claims, err := service.Parse(token)

	require.Nil(t, claims)
	requireUnauthorized(t, err, "token expired")
}

func TestAPIToken_NeverExpires(t *testing.T) {
	service := newTestService(t)

	token, err := service.IssueAPI("admin", "api-token-id")
	require.NoError(t, err)

	service.now = func() time.Time { return time.Now().AddDate(20, 0, 0) }

	claims, err := service.Parse(token)
	require.NoError(t, err)

	require.Equal(t, entity.TokenAPI, claims.Type)
	require.Equal(t, "admin", claims.Subject)
	require.Equal(t, "api-token-id", claims.ID)
	require.Nil(t, claims.ExpiresAt)
	require.Zero(t, claims.SessionVersion)
}

func TestIssueAPI_RequiresAnID(t *testing.T) {
	token, err := newTestService(t).IssueAPI("admin", "")

	require.Error(t, err)
	require.Empty(t, token)
}

func TestParse_RejectsInvalidTokens(t *testing.T) {
	service := newTestService(t)
	now := time.Now()

	valid, err := service.IssueAPI("admin", "id")
	require.NoError(t, err)

	otherService, err := New(bytes.Repeat([]byte("x"), MinKeySize))
	require.NoError(t, err)

	otherKey, err := otherService.IssueAPI("admin", "id")
	require.NoError(t, err)

	parts := strings.Split(valid, ".")
	tempered := parts[0] + "." + parts[1] + "x." + parts[2]

	registered := jwtlib.RegisteredClaims{Subject: "admin", ID: "id", IssuedAt: jwtlib.NewNumericDate(now)}

	testCases := []struct {
		name  string
		token string
	}{
		{"empty", ""},
		{"malformed", "not-a-jwt"},
		{"signed with another key", otherKey},
		{"tempered payload", tempered},
		{"alg none", forge(t, jwtlib.SigningMethodNone, claims{Type: entity.TokenAPI, RegisteredClaims: registered}, jwtlib.UnsafeAllowNoneSignatureType)},
		{"HS512 with the right key", forge(t, jwtlib.SigningMethodHS512, claims{Type: entity.TokenAPI, RegisteredClaims: registered}, testKey)},
		{"unknown type", forge(t, jwtlib.SigningMethodHS256, claims{Type: "refresh", RegisteredClaims: registered}, testKey)},
		{"session without expiry", forge(t, jwtlib.SigningMethodHS256, claims{Type: entity.TokenSession, Version: 1, RegisteredClaims: registered}, testKey)},
		{"without subject", forge(t, jwtlib.SigningMethodHS256, claims{Type: entity.TokenAPI, ID: "id"}, testKey)},
		{"without id", forge(t, jwtlib.SigningMethodHS256, claims{Type: entity.TokenAPI, Subject: "admin"}, testKey)},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := service.Parse(tt.token)

			require.Nil(t, parsed)
			requireUnauthorized(t, err, "invalid token")
		})
	}
}

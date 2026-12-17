package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/luanmateuz/proipam/pkg/errors"
)

const (
	signingKeyBytes = 32
	apiTokenIDBytes = 16
)

var bcryptCost = bcrypt.DefaultCost

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func passwordMatches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func randomBytes(size int) ([]byte, error) {
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return nil, errors.NewInternalError("failed to generate random bytes", fmt.Errorf("crypto/rand: %w", err))
	}

	return buffer, nil
}

func randomID(size int) (string, error) {
	buffer, err := randomBytes(size)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(buffer), nil
}

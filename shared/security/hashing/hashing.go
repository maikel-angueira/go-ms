// Package hashing provides password hashing utilities.
package hashing

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// DefaultCost is the default bcrypt cost factor.
const DefaultCost = 12

// HashPassword creates a bcrypt hash of the password.
func HashPassword(password string) (string, error) {
	if len(password) == 0 {
		return "", fmt.Errorf("password cannot be empty")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	return string(hash), nil
}

// VerifyPassword compares a password with a bcrypt hash.
func VerifyPassword(password, hash string) error {
	if len(password) == 0 || len(hash) == 0 {
		return fmt.Errorf("password and hash cannot be empty")
	}

	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// IsHashed checks if a string looks like a bcrypt hash.
func IsHashed(s string) bool {
	// bcrypt hashes start with $2a$, $2b$, or $2y$
	return len(s) >= 60 && (s[:4] == "$2a$" || s[:4] == "$2b$" || s[:4] == "$2y$")
}
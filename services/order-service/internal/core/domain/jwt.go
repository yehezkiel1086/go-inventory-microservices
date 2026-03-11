package domain

import "github.com/golang-jwt/jwt/v5"

type TokenPurpose string

const (
	AuthToken         TokenPurpose = "auth"
	ConfirmationToken TokenPurpose = "confirmation"
)

type JWTClaims struct {
	ID      uint         `json:"id"`
	Email   string       `json:"email"`
	Role    string       `json:"role"`
	Purpose TokenPurpose `json:"purpose"`
	jwt.RegisteredClaims
}

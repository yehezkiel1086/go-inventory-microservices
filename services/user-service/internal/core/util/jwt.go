package util

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
)

func GenerateJWTToken(conf *config.JWT, user *domain.User) (string, error) {
	return generateToken(conf, user, domain.AuthToken)
}

func GenerateConfirmationToken(conf *config.JWT, user *domain.User) (string, error) {
	return generateToken(conf, user, domain.ConfirmationToken)
}

func generateToken(conf *config.JWT, user *domain.User, purpose domain.TokenPurpose) (string, error) {
	duration, err := strconv.Atoi(conf.Duration)
	if err != nil {
		return "", fmt.Errorf("invalid jwt duration config: %w", err)
	}

	claims := domain.JWTClaims{
		ID:      user.ID,
		Email:   user.Email,
		Role:    user.Role,
		Purpose: purpose,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(duration) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(conf.Secret))
}

func ParseConfirmationToken(conf *config.JWT, tokenString string) (*domain.JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &domain.JWTClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(conf.Secret), nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid or expired confirmation token")
	}

	claims, ok := token.Claims.(*domain.JWTClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	// reject auth tokens used on the confirmation endpoint
	if claims.Purpose != domain.ConfirmationToken {
		return nil, fmt.Errorf("token is not a confirmation token")
	}

	return claims, nil
}

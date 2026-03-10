package port

import (
	"context"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *domain.User) (*domain.UserResponse, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUsers(ctx context.Context) ([]domain.UserResponse, error)
	ConfirmEmail(ctx context.Context, userID uint) error
}

type ConfirmationRepository interface {
	SendConfirmationEmail(ctx context.Context, email, confirmationLink string) error
}

type UserService interface {
	RegisterUser(ctx context.Context, user *domain.User) (*domain.UserResponse, error)
	GetUsers(ctx context.Context) ([]domain.UserResponse, error)
	ConfirmEmail(ctx context.Context, token string) error
}

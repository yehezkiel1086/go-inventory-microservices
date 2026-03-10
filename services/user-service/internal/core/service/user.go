package service

import (
	"context"
	"log/slog"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/port"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/util"
)

type UserService struct {
	userRepo  port.UserRepository
	notifRepo port.NotificationRepository
}

func NewUserService(userRepo port.UserRepository, notifRepo port.NotificationRepository) *UserService {
	return &UserService{userRepo: userRepo, notifRepo: notifRepo}
}

func (us *UserService) RegisterUser(ctx context.Context, user *domain.User) (*domain.UserResponse, error) {
	hashedPwd, err := util.HashPassword(user.Password)
	if err != nil {
		return nil, err
	}
	user.Password = hashedPwd

	res, err := us.userRepo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	// publish notification — log on failure, don't fail the registration
	if err := us.notifRepo.SendEmailNotification(ctx, user.Email); err != nil {
		slog.Warn("failed to send registration notification", "email", user.Email, "error", err)
	}

	return res, nil
}

func (us *UserService) GetUsers(ctx context.Context) ([]domain.UserResponse, error) {
	return us.userRepo.GetUsers(ctx)
}

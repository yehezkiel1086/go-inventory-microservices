package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/port"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/util"
)

type UserService struct {
	conf        *config.JWT
	httpConf    *config.HTTP
	userRepo    port.UserRepository
	notifRepo   port.NotificationRepository
	confirmRepo port.ConfirmationRepository
}

func NewUserService(
	conf *config.JWT,
	httpConf *config.HTTP,
	userRepo port.UserRepository,
	notifRepo port.NotificationRepository,
	confirmRepo port.ConfirmationRepository,
) *UserService {
	return &UserService{
		conf:        conf,
		httpConf:    httpConf,
		userRepo:    userRepo,
		notifRepo:   notifRepo,
		confirmRepo: confirmRepo,
	}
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

	// generate confirmation token
	confirmToken, err := util.GenerateConfirmationToken(us.conf, user)
	if err != nil {
		slog.Warn("failed to generate confirmation token", "email", user.Email, "error", err)
		return res, nil
	}

	// build confirmation link pointing back to user-service confirm endpoint
	confirmLink := fmt.Sprintf("http://%s:%s/api/v1/confirm-email?token=%s", us.httpConf.Host, us.httpConf.Port, confirmToken)

	// publish to confirmation_queue
	if err := us.confirmRepo.SendConfirmationEmail(ctx, user.Email, confirmLink); err != nil {
		slog.Warn("failed to publish confirmation email", "email", user.Email, "error", err)
	}

	// publish generic welcome notification
	if err := us.notifRepo.SendEmailNotification(ctx, user.Email); err != nil {
		slog.Warn("failed to send registration notification", "email", user.Email, "error", err)
	}

	return res, nil
}

func (us *UserService) ConfirmEmail(ctx context.Context, token string) error {
	claims, err := util.ParseConfirmationToken(us.conf, token)
	if err != nil {
		return err
	}

	return us.userRepo.ConfirmEmail(ctx, claims.ID)
}

func (us *UserService) GetUsers(ctx context.Context) ([]domain.UserResponse, error) {
	return us.userRepo.GetUsers(ctx)
}

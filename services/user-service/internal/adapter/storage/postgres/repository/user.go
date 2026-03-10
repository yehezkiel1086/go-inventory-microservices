package repository

import (
	"context"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/storage/postgres"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
)

type UserRepository struct {
	db *postgres.DB
}

func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{db}
}

func (ur *UserRepository) CreateUser(ctx context.Context, user *domain.User) (*domain.UserResponse, error) {
	db := ur.db.GetDB()
	if err := db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}
	return &domain.UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Role:        user.Role,
		IsConfirmed: user.IsConfirmed,
	}, nil
}

func (ur *UserRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	db := ur.db.GetDB()
	var user domain.User
	if err := db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *UserRepository) GetUsers(ctx context.Context) ([]domain.UserResponse, error) {
	db := ur.db.GetDB()
	var users []domain.User
	if err := db.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, err
	}

	responses := make([]domain.UserResponse, len(users))
	for i, u := range users {
		responses[i] = domain.UserResponse{
			ID:          u.ID,
			Email:       u.Email,
			Name:        u.Name,
			Role:        u.Role,
			IsConfirmed: u.IsConfirmed,
		}
	}
	return responses, nil
}

func (ur *UserRepository) ConfirmEmail(ctx context.Context, userID uint) error {
	db := ur.db.GetDB()
	return db.WithContext(ctx).
		Model(&domain.User{}).
		Where("id = ?", userID).
		Update("is_confirmed", true).
		Error
}

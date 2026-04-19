package services

import (
	"auth_user/config"
	"auth_user/models"
	"auth_user/schemas"
	"auth_user/security"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserService interface {
	SignUp(user models.User) error
	SignIn(email, password string) (string, string, error)
	RefreshAccessToken(refreshToken string) (string, error)
	EditMyProfile(userID uint, data schemas.UpdateRegisterUser) error
	EndSession(userID uint, refreshToken string) error
}

type userService struct{}

func NewUserServices() UserService {
	return &userService{}
}

var (
	ErrEmailAlreadyExists = errors.New("Email already exists")
	ErrEmailOrPassword    = errors.New("Invalid email or password")
	ErrRedis              = errors.New("Failed to save refresh token to Redis")
	ErrTokenInvalid       = errors.New("Failed to create token")
	ErrUserNotFound       = errors.New("User not found")
	ErrNoFieldsToUpdate   = errors.New("No fields to update")
)

func (s *userService) SignUp(user models.User) error {
	tx := config.DB.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var existingUser models.User
	if err := tx.Where("email = ?", user.Email).First(&existingUser).Error; err == nil {
		tx.Rollback()
		return ErrEmailAlreadyExists
	}

	hash, err := security.HashPassword(user.Password)
	if err != nil {
		tx.Rollback()
		return err
	}
	user.Password = hash

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *userService) SignIn(email, password string) (string, string, error) {
	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return "", "", ErrEmailOrPassword
	}

	if !security.CheckPassword(user.Password, password) {
		return "", "", ErrEmailOrPassword
	}

	accessToken, err := security.GenerateAccessToken(user.ID)
	if err != nil {
		return "", "", ErrTokenInvalid
	}
	refreshToken, err := security.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", ErrTokenInvalid
	}
	err = config.RedisClient.Set(config.Ctx, refreshToken, user.ID, 14*24*time.Hour).Err()
	if err != nil {
		return "", "", ErrRedis
	}

	return accessToken, refreshToken, nil
}

func (s *userService) RefreshAccessToken(refreshToken string) (string, error) {
	userID, err := security.ParseRefreshToken(refreshToken)
	if err != nil {
		return "", ErrTokenInvalid
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return "", ErrUserNotFound
	}

	accessToken, err := security.GenerateAccessToken(user.ID)
	if err != nil {
		return "", ErrTokenInvalid
	}

	return accessToken, nil
}

func (s *userService) EditMyProfile(userID uint, data schemas.UpdateRegisterUser) error {
	updates := map[string]interface{}{}

	if data.Name != nil {
		updates["name"] = *data.Name
	}
	if data.Surname != nil {
		updates["surname"] = *data.Surname
	}
	if data.Address != nil {
		updates["address"] = *data.Address
	}
	if data.Phone != nil {
		updates["phone"] = *data.Phone
	}
	if data.Email != nil {
		updates["email"] = *data.Email
	}
	if data.Password != nil {
		hash, err := security.HashPassword(*data.Password)
		if err != nil {
			return err
		}
		updates["password"] = hash
	}

	if len(updates) == 0 {
		return ErrNoFieldsToUpdate
	}

	result := config.DB.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (s *userService) EndSession(userID uint, refreshToken string) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
	}

	err := config.RedisClient.Del(config.Ctx, refreshToken).Err()
	if err != nil && err != redis.Nil {
		return err
	}
	return nil
}

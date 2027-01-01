package data

import (
	"context"
	"errors"
	udtos "neurufluventlocalcloud/server/internal/users/dtos"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(ctx context.Context, body udtos.UserDTO) (int64, error)
	GetById(ctx context.Context, Id int64) (*UserEntity, error)
	Delete(ctx context.Context, Id int64) (bool, error)
	GetByEmail(ctx context.Context, email string) (*UserEntity, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, body udtos.UserDTO) (int64, error) {
	entity := UserEntity{
		Email:        body.Email,
		Username:     body.Username,
		PasswordHash: body.Password,
		Role:         body.Role,
	}

	if err := r.db.WithContext(ctx).Create(&entity).Error; err != nil {
		return 0, err
	}
	return entity.ID, nil
}

func (r *userRepository) GetById(ctx context.Context, Id int64) (*UserEntity, error) {
	var entity UserEntity
	err := r.db.WithContext(ctx).First(&entity, Id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	domainUser := UserEntity{
		ID:           entity.ID,
		Email:        entity.Email,
		Username:     entity.Username,
		PasswordHash: entity.PasswordHash,
		Role:         entity.Role,
	}

	return &domainUser, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*UserEntity, error) {
	var entity UserEntity

	err := r.db.WithContext(ctx).Where("email = ?", email).First(&entity).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	domainUser := UserEntity{
		ID:           entity.ID,
		Email:        entity.Email,
		Username:     entity.Username,
		PasswordHash: entity.PasswordHash,
		Role:         entity.Role,
	}

	return &domainUser, nil
}

func (r *userRepository) Delete(ctx context.Context, id int64) (bool, error) {
	res := r.db.WithContext(ctx).Delete(&UserEntity{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	return true, nil
}

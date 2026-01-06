package user_repository

import (
	"context"
	"errors"
	"gerenciamento/internal/domain/user"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db}
}

func (r *UserRepository) CreateUser(ctx context.Context, u *user.User) error{
	if u == nil{
		return errors.New("não foi possivel criar usuário")
	}

	return r.db.WithContext(ctx).Create(u).Error
}

func (r *UserRepository) GetUserById(ctx context.Context, id uint) (*user.User, error){
	var u user.User

	result := r.db.WithContext(ctx).First(&u, id)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, user.ErrUserNotFound
		}
		return nil, result.Error
	}

	return &u, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*user.User, error){
	var u user.User

	result := r.db.WithContext(ctx).Where("email = ?", email).First(&u)

	if result.Error != nil{
		if result.Error == gorm.ErrRecordNotFound{
			return nil, nil
		}
		return nil, result.Error
	}

	return &u, nil
}
package repository

import (
	"go-user-manager/database"
	"go-user-manager/internal/model"

	"github.com/google/uuid"
)

type UserRepository interface {
	FindAll() ([]model.User, error)
	FindByID(id uuid.UUID) (model.User, error)
	Create(user *model.User) error
	Update(user *model.User) error
	Delete(id uuid.UUID) error
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) FindAll() ([]model.User, error) {
	var users []model.User
	result := database.MDB.Find(&users)
	return users, result.Error
}

func (r *userRepository) FindByID(id uuid.UUID) (model.User, error) {
	var user model.User
	result := database.MDB.First(&user, "id = ?", id)
	return user, result.Error
}

func (r *userRepository) Create(user *model.User) error {
	result := database.MDB.Create(user)
	return result.Error
}

func (r *userRepository) Update(user *model.User) error {
	result := database.MDB.Save(user)
	return result.Error
}

func (r *userRepository) Delete(id uuid.UUID) error {
	result := database.MDB.Delete(&model.User{}, "id = ?", id)
	return result.Error
}

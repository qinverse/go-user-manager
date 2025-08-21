package service

import (
	"go-user-manager/internal/model"
	"go-user-manager/internal/repository"

	"github.com/google/uuid"
)

type UserService interface {
	GetAllUsers() ([]model.User, error)
	GetUserByID(id uuid.UUID) (model.User, error)
	CreateUser(user *model.User) error
	UpdateUser(id uuid.UUID, user *model.User) error
	DeleteUser(id uuid.UUID) error
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetAllUsers() ([]model.User, error) {
	return s.userRepo.FindAll()
}

func (s *userService) GetUserByID(id uuid.UUID) (model.User, error) {
	return s.userRepo.FindByID(id)
}

func (s *userService) CreateUser(user *model.User) error {
	return s.userRepo.Create(user)
}

func (s *userService) UpdateUser(id uuid.UUID, user *model.User) error {
	existingUser, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}

	// 更新字段
	existingUser.Name = user.Name
	existingUser.Email = user.Email
	existingUser.Age = user.Age

	return s.userRepo.Update(&existingUser)
}

func (s *userService) DeleteUser(id uuid.UUID) error {
	return s.userRepo.Delete(id)
}

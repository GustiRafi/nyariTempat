package service

import (
	"errors"
	"nyariTempat/internal/model"
	"nyariTempat/internal/repository"
)

type UserService struct {
	Repo *repository.UserRepository
}

// CreateUser creates a new user with hashed password
func (s *UserService) CreateUser(req *model.CreateUserRequest) (*model.User, error) {
	// Check if email already exists
	existing, err := s.Repo.GetByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	role := req.Role
	if role == "" {
		role = "admin"
	}

	user := &model.User{
		Email:    req.Email,
		Password: hashedPassword,
		Name:     req.Name,
		Role:     role,
	}

	err = s.Repo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetAllUsers returns all users
func (s *UserService) GetAllUsers() ([]model.User, error) {
	return s.Repo.GetAll()
}

// GetUserByID returns a user by ID
func (s *UserService) GetUserByID(id int64) (*model.User, error) {
	return s.Repo.GetByID(id)
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(id int64, req *model.UpdateUserRequest) (*model.User, error) {
	user, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Check if email is being changed and already exists
	if req.Email != "" && req.Email != user.Email {
		existing, err := s.Repo.GetByEmail(req.Email)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("email already exists")
		}
		user.Email = req.Email
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Role != "" {
		user.Role = req.Role
	}

	err = s.Repo.Update(user)
	if err != nil {
		return nil, err
	}

	// Update password if provided
	if req.Password != "" {
		hashedPassword, err := HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		err = s.Repo.UpdatePassword(id, hashedPassword)
		if err != nil {
			return nil, err
		}
	}

	return user, nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(id int64) error {
	user, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	return s.Repo.Delete(id)
}

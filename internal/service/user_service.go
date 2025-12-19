package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"user-management-api/internal/models"
	"user-management-api/internal/repository"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidDob      = errors.New("date of birth cannot be in the future")
	ErrInvalidDateFormat = errors.New("invalid date format")
)

// UserService defines the business logic for user operations
type UserService interface {
	CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.CreateUserResponse, error)
	GetUser(ctx context.Context, id int32) (*models.UserResponse, error)
	ListUsers(ctx context.Context) ([]*models.UserResponse, error)
	UpdateUser(ctx context.Context, id int32, req *models.UpdateUserRequest) (*models.CreateUserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

// userService implements UserService
type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a new user service instance
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

// CreateUser handles user creation with validation
func (s *userService) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.CreateUserResponse, error) {
	// Parse and validate date of birth
	dob, err := models.ParseDob(req.Dob)
	if err != nil {
		return nil, ErrInvalidDateFormat
	}

	// Ensure dob is not in the future
	if dob.After(time.Now()) {
		return nil, ErrInvalidDob
	}

	// Create user in repository
	user, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return nil, err
	}

	return &models.CreateUserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  models.FormatDob(user.Dob),
	}, nil
}

// GetUser retrieves a user by ID and calculates their age
func (s *userService) GetUser(ctx context.Context, id int32) (*models.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  models.FormatDob(user.Dob),
		Age:  calculateAge(user.Dob),
	}, nil
}

// ListUsers retrieves all users and calculates their ages
func (s *userService) ListUsers(ctx context.Context) ([]*models.UserResponse, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*models.UserResponse, len(users))
	for i, user := range users {
		result[i] = &models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			Dob:  models.FormatDob(user.Dob),
			Age:  calculateAge(user.Dob),
		}
	}

	return result, nil
}

// UpdateUser modifies an existing user's information
func (s *userService) UpdateUser(ctx context.Context, id int32, req *models.UpdateUserRequest) (*models.CreateUserResponse, error) {
	// Parse and validate date of birth
	dob, err := models.ParseDob(req.Dob)
	if err != nil {
		return nil, ErrInvalidDateFormat
	}

	// Ensure dob is not in the future
	if dob.After(time.Now()) {
		return nil, ErrInvalidDob
	}

	// Update user in repository
	user, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &models.CreateUserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  models.FormatDob(user.Dob),
	}, nil
}

// DeleteUser removes a user by ID
func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		return err
	}
	return nil
}

// calculateAge calculates the age based on date of birth
// This correctly handles birthdays that haven't occurred yet this year
func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// If birthday hasn't occurred this year yet, subtract one from age
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	return age
}

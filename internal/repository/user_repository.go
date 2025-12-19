package repository

import (
	"context"
	"database/sql"
	"time"

	"user-management-api/db/sqlc"
	"user-management-api/internal/models"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (*models.User, error)
	GetByID(ctx context.Context, id int32) (*models.User, error)
	List(ctx context.Context) ([]*models.User, error)
	Update(ctx context.Context, id int32, name string, dob time.Time) (*models.User, error)
	Delete(ctx context.Context, id int32) error
}

// userRepository implements UserRepository using SQLC
type userRepository struct {
	queries *sqlc.Queries
}

// NewUserRepository creates a new user repository instance
func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{
		queries: sqlc.New(db),
	}
}

// Create inserts a new user into the database
func (r *userRepository) Create(ctx context.Context, name string, dob time.Time) (*models.User, error) {
	user, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        user.ID,
		Name:      user.Name,
		Dob:       user.Dob,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}, nil
}

// GetByID retrieves a user by their ID
func (r *userRepository) GetByID(ctx context.Context, id int32) (*models.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        user.ID,
		Name:      user.Name,
		Dob:       user.Dob,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}, nil
}

// List retrieves all users from the database
func (r *userRepository) List(ctx context.Context) ([]*models.User, error) {
	users, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*models.User, len(users))
	for i, user := range users {
		result[i] = &models.User{
			ID:        user.ID,
			Name:      user.Name,
			Dob:       user.Dob,
			CreatedAt: user.CreatedAt.Time,
			UpdatedAt: user.UpdatedAt.Time,
		}
	}

	return result, nil
}

// Update modifies an existing user's information
func (r *userRepository) Update(ctx context.Context, id int32, name string, dob time.Time) (*models.User, error) {
	user, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		Name: name,
		Dob:  dob,
		ID:   id,
	})
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        user.ID,
		Name:      user.Name,
		Dob:       user.Dob,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}, nil
}

// Delete removes a user from the database
func (r *userRepository) Delete(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

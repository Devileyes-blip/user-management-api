package models

import "time"

// CreateUserRequest represents the request body for creating a user
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	Dob  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UpdateUserRequest represents the request body for updating a user
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	Dob  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UserResponse represents the API response for a user with calculated age
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  int    `json:"age"`
}

// CreateUserResponse represents the response after creating a user
type CreateUserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
}

// ParseDob parses the dob string into a time.Time
func ParseDob(dobStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dobStr)
}

// FormatDob formats a time.Time into a dob string
func FormatDob(t time.Time) string {
	return t.Format("2006-01-02")
}

package models

import "time"

// User represents the database model for a user
type User struct {
	ID        int32     `json:"id"`
	Name      string    `json:"name"`
	Dob       time.Time `json:"dob"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

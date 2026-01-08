package user

import "time"

// User represents a user in the system.
type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreateUserDTO contains the data required to create a new user.
type CreateUserDTO struct {
	Email    string
	Password string
}

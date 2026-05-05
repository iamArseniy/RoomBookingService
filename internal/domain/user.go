package domain

import "time"

type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
	UserRoleUser  UserRole = "user"
)

type User struct {
	ID           string
	Email        string
	PasswordHash *string
	Role         UserRole
	CreatedAt    time.Time
}
type Claims struct {
	UserID string   `json:"user_id"`
	Role   UserRole `json:"role"`
}

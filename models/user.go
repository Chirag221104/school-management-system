package models

import (
	"time"
)

type Role string

const (
	RoleAdmin   Role = "Admin"
	RoleStudent Role = "Student"
)

type User struct {
	UserID       uint      `gorm:"column:user_id;primaryKey;autoIncrement" json:"user_id"`
	Username     string    `gorm:"column:username;type:varchar(50);not null;unique" json:"username" binding:"required"`
	PasswordHash string    `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	Role         Role      `gorm:"column:role;type:enum('Admin','Student');not null" json:"role" binding:"required"`
	StudentID    *uint     `gorm:"column:student_id;index" json:"student_id,omitempty"`
	Student      *Student  `gorm:"foreignKey:StudentID;references:StudentID" json:"student,omitempty"`
	IsActive     bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName specifies the table name for GORM
func (User) TableName() string {
	return "users"
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents authentication response
type LoginResponse struct {
	Token     string `json:"token"`
	UserID    uint   `json:"user_id"`
	Username  string `json:"username"`
	Role      Role   `json:"role"`
	ExpiresAt int64  `json:"expires_at"`
}

// RegisterRequest represents user registration
type RegisterRequest struct {
	Username  string `json:"username" binding:"required"`
	Password  string `json:"password" binding:"required,min=6"`
	Role      Role   `json:"role" binding:"required"`
	StudentID *uint  `json:"student_id,omitempty"`
}

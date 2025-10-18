package models

import (
	"time"
)

type Student struct {
	StudentID      uint      `gorm:"column:student_id;primaryKey;autoIncrement" json:"student_id"`
	FirstName      string    `gorm:"column:first_name;type:varchar(50);not null" json:"first_name" binding:"required"`
	LastName       string    `gorm:"column:last_name;type:varchar(50);not null" json:"last_name" binding:"required"`
	Email          string    `gorm:"column:email;type:varchar(100);unique" json:"email" binding:"required,email"`
	Grade          string    `gorm:"column:grade;type:varchar(20)" json:"grade"`
	EnrollmentDate string `gorm:"column:enrollment_date;type:date;not null" json:"enrollment_date" binding:"required"`
	Phone          string    `gorm:"column:phone;type:varchar(20)" json:"phone"`
	Address        string    `gorm:"column:address;type:text" json:"address"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName specifies the table name for GORM
func (Student) TableName() string {
	return "students"
}

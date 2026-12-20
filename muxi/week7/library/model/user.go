package model

import "time"

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusDisabled UserStatus = "disabled"
)

type User struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	Username  string     `json:"username" gorm:"size:50;not null;uniqueIndex"`
	Name      string     `json:"name" gorm:"size:50;not null"`
	Password  *string    `json:"-" gorm:"size:255"`
	Status    UserStatus `json:"status" gorm:"size:20;not null;default:active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

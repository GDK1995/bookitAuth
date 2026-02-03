package entities

import "time"

type UserAuth struct {
	ID           int    `gorm:"primaryKey"`
	Email        string `gorm:"unique;not null"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"type:user_role;not null"`
	CreatedAt    time.Time
}

type LoginResponse struct {
	Token string `json:"token"`
}

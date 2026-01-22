package models

import "time"

type User struct {
	ID           uint `gorm:"PRIMARYKEY"`
	Name         string
	Email        string `gorm:"unique"`
	Password     string
	RefreshToken string
	CreateAt     time.Time
}

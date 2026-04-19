package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `json:"name" gorm:"size:90;not null"`
	Surname  string `json:"surname" gorm:"size:90;not null"`
	Address  string `json:"address" gorm:"size:80"`
	Phone    string `json:"phone" gorm:"size:20;uniqueIndex;not null"`
	Email    string `json:"email" gorm:"size:255;uniqueIndex;not null"`
	Password string `json:"password" gorm:"size:255;not null"`
}

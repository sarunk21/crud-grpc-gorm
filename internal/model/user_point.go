package model

import "gorm.io/gorm"

type UserPoint struct {
	gorm.Model
	UserID uint `gorm:"not null"`
	User   User `gorm:"foreignKey:UserID"`
	Points int  `gorm:"default:0"`
}

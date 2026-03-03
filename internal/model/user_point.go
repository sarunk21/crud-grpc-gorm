package model

import "gorm.io/gorm"

type UserPoint struct {
	gorm.Model
	UserID uint
	Points int `gorm:"default:0"`
}

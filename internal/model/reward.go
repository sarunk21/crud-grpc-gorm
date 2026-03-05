package model

import "gorm.io/gorm"

type Reward struct {
	gorm.Model
	Name          string `gorm:"not null"`
	Description   string `gorm:"not null"`
	PointRequired int    `gorm:"not null"`
	Stock         int    `gorm:"not null"`
	IsActive      bool   `gorm:"not null"`
	ImageURL      string `gorm:"not null"`
}

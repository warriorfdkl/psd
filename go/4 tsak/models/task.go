package models

import "gorm.io/gorm"

type Task struct {
	ID        uint   `gorm:"primarykey" json:"id"`
	Task      string `gorm:"not null" json:"task"`
	IsDone    bool   `json:"is_done"`
	DeletedAt *bool  `gorm:"default:false" json:"-"`
}

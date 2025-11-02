package database

import (
	"go-migrate-crud/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("tasks.db"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Удалено AutoMigrate согласно требованиям
	// db.AutoMigrate(&models.Task{})

	return db, nil
}
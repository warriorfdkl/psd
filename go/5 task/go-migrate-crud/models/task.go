package models

type Task struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	Task      string `json:"task"`
	IsDone    bool   `json:"is_done" gorm:"default:false"`
	DeletedAt bool   `json:"deleted_at" gorm:"default:false"`
}
package models

import (
	"time"
	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	ID          string    `gorm:"primaryKey;type:varchar(255)" json:"id"`
	Title       string    `gorm:"type:varchar(255);not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Completed   bool      `gorm:"default:false" json:"completed"`
	UserID      string    `gorm:"type:varchar(255);not null;index" json:"user_id"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Task) TableName() string {
	return "tasks"
}

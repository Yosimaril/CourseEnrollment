package models

import (
	"time"

	"gorm.io/gorm"
)

type BaseId struct {
	ID uint `json:"id" gorm:"primaryKey"`
}

type BaseTimestamp struct {
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}
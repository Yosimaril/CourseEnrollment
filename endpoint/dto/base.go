package dto

import (
	"time"

	"gorm.io/gorm"
)

type BaseId struct {
	ID string `json:"id"`
}

type BaseUlid struct {
	Ulid string `json:"ulid"`
}

type BaseTimestamp struct {
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

func TimestampFromModel(createdAt, updatedAt time.Time, deletedAt gorm.DeletedAt) BaseTimestamp {
	var deleted *time.Time
	if deletedAt.Valid {
		t := deletedAt.Time
		deleted = &t
	}

	return BaseTimestamp{
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		DeletedAt: deleted,
	}
}

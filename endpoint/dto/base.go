package dto

import "time"

type BaseId struct {
	ID uint `json:"id"`
}

type BaseUlid struct {
	Ulid string `json:"ulid"`
}

type BaseTimestamp struct {
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

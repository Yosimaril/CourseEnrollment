package models

import (
	"yosimaril/CourseEnrollment/utils/helpers"

	"gorm.io/gorm"
)

type Admin struct {
	BaseId
	Ulid     string `json:"ulid" gorm:"size:26;not null;unique"`
	Username string `json:"username" gorm:"size:255;not null;unique"`
	Email    string `json:"email" gorm:"size:255;not null;unique"`
	Password string `json:"-" gorm:"size:255;not null"`

	BaseTimestamp
}

func (a *Admin) BeforeCreate(_ *gorm.DB) error {
	if a.Ulid == "" {
		ulid, err := helpers.GenerateULID()
		if err != nil {
			return err
		}
		a.Ulid = ulid
	}
	return nil
}

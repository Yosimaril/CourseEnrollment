package models

import (
	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/utils/helpers"

	"gorm.io/gorm"
)

type CoursePlanItem struct {
	CoursePlanID uint                           `json:"course_plan_id" gorm:"primaryKey"`
	CourseID     uint                           `json:"course_id" gorm:"primaryKey"`
	Ulid         string                         `json:"ulid" gorm:"size:26;not null;unique"`
	Status       constants.CoursePlanItemStatus `json:"status" gorm:"type:ENUM('PENDING','APPROVED','REJECTED');not null;default:'PENDING'"`
	Remarks      *string                        `json:"remarks"`

	BaseTimestamp

	CoursePlan CoursePlan `json:"course_plan" gorm:"foreignKey:CoursePlanID"`
	Course     Course     `json:"course" gorm:"foreignKey:CourseID"`
}

func (cpi *CoursePlanItem) BeforeCreate(_ *gorm.DB) error {
	if cpi.Ulid == "" {
		ulid, err := helpers.GenerateULID()
		if err != nil {
			return err
		}
		cpi.Ulid = ulid
	}
	return nil
}

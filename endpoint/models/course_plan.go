package models

import (
	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/utils/helpers"

	"gorm.io/gorm"
)

type CoursePlan struct {
	BaseId
	StudentID uint                       `json:"student_id" gorm:"not null"`
	Ulid      string                     `json:"ulid" gorm:"size:26;not null;unique"`
	Status    constants.CoursePlanStatus `json:"status" gorm:"type:ENUM('DRAFT','APPROVED','PARTIALLY_APPROVED','REJECTED','SUBMITTED');not null"`

	BaseTimestamp

	Student Student          `json:"student" gorm:"foreignKey:StudentID"`
	Items   []CoursePlanItem `json:"course_plan_items" gorm:"foreignKey:CoursePlanID"`
}

func (cp *CoursePlan) BeforeCreate(_ *gorm.DB) error {
	if cp.Ulid == "" {
		ulid, err := helpers.GenerateULID()
		if err != nil {
			return err
		}
		cp.Ulid = ulid
	}
	return nil
}

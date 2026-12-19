package response

import (
	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/dto"
)

type CoursePlanResponse struct {
	dto.BaseId
	dto.BaseUlid

	StudentID uint                       `json:"student_id"`
	Status    constants.CoursePlanStatus `json:"status"`

	dto.BaseTimestamp
}

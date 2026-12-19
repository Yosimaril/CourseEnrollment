package response

import (
	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/dto"
)

type CoursePlanItemResponse struct {
	dto.BaseUlid

	CoursePlanID uint                           `json:"course_plan_id"`
	CourseID     uint                           `json:"course_id"`
	Status       constants.CoursePlanItemStatus `json:"status"`
	Remarks      *string                        `json:"remarks,omitempty"`

	dto.BaseTimestamp
}

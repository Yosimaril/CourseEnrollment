package request

import "yosimaril/CourseEnrollment/constants"

type CreateCoursePlanItemRequest struct {
	CoursePlanID string                         `json:"course_plan_id" binding:"required"`
	CourseID     string                         `json:"course_id" binding:"required"`
	Status       constants.CoursePlanItemStatus `json:"status" binding:"required,oneof=PENDING APPROVED REJECTED"`
	Remarks      *string                        `json:"remarks" binding:"omitempty"`
}

type UpdateCoursePlanItemRequest struct {
	Status  *constants.CoursePlanItemStatus `json:"status" binding:"omitempty,oneof=PENDING APPROVED REJECTED"`
	Remarks *string                         `json:"remarks" binding:"omitempty"`
}

type PickCourseRequest struct {
	CourseID string `json:"course_id" binding:"required"`
}

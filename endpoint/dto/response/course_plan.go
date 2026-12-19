package response

import (
	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/dto"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/utils/idcipher"
)

type CoursePlanResponse struct {
	dto.BaseId
	dto.BaseUlid

	StudentID string                     `json:"student_id"`
	Status    constants.CoursePlanStatus `json:"status"`
	Student   *StudentResponse           `json:"student,omitempty"`
	Items     []CoursePlanItemResponse   `json:"course_plan_items"`

	dto.BaseTimestamp
}

func NewCoursePlanResponse(plan models.CoursePlan) (CoursePlanResponse, error) {
	encID, err := idcipher.EncryptID(idcipher.ScopeCoursePlan, plan.ID)
	if err != nil {
		return CoursePlanResponse{}, err
	}

	encStudentID, err := idcipher.EncryptID(idcipher.ScopeStudent, plan.StudentID)
	if err != nil {
		return CoursePlanResponse{}, err
	}

	var studentResp *StudentResponse
	if plan.Student.ID != 0 {
		sr, err := NewStudentResponse(plan.Student)
		if err != nil {
			return CoursePlanResponse{}, err
		}
		studentResp = &sr
	}

	itemsResp, err := NewCoursePlanItemListResponse(plan.Items)
	if err != nil {
		return CoursePlanResponse{}, err
	}

	return CoursePlanResponse{
		BaseId:        dto.BaseId{ID: encID},
		BaseUlid:      dto.BaseUlid{Ulid: plan.Ulid},
		StudentID:     encStudentID,
		Status:        plan.Status,
		Student:       studentResp,
		Items:         itemsResp,
		BaseTimestamp: dto.TimestampFromModel(plan.CreatedAt, plan.UpdatedAt, plan.DeletedAt),
	}, nil
}

func NewCoursePlanListResponse(plans []models.CoursePlan) ([]CoursePlanResponse, error) {
	res := make([]CoursePlanResponse, 0, len(plans))
	for _, plan := range plans {
		mapped, err := NewCoursePlanResponse(plan)
		if err != nil {
			return nil, err
		}
		res = append(res, mapped)
	}
	return res, nil
}

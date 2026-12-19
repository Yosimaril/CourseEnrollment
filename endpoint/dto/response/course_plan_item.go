package response

import (
	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/dto"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/utils/idcipher"
)

type CoursePlanItemResponse struct {
	dto.BaseUlid

	CoursePlanID string                         `json:"course_plan_id"`
	CourseID     string                         `json:"course_id"`
	Status       constants.CoursePlanItemStatus `json:"status"`
	Remarks      *string                        `json:"remarks,omitempty"`
	Course       *CourseResponse                `json:"course,omitempty"`

	dto.BaseTimestamp
}

func NewCoursePlanItemResponse(item models.CoursePlanItem) (CoursePlanItemResponse, error) {
	encPlanID, err := idcipher.EncryptID(idcipher.ScopeCoursePlan, item.CoursePlanID)
	if err != nil {
		return CoursePlanItemResponse{}, err
	}

	encCourseID, err := idcipher.EncryptID(idcipher.ScopeCourse, item.CourseID)
	if err != nil {
		return CoursePlanItemResponse{}, err
	}

	var courseResp *CourseResponse
	if item.Course.ID != 0 {
		cr, err := NewCourseResponse(item.Course)
		if err != nil {
			return CoursePlanItemResponse{}, err
		}
		courseResp = &cr
	}

	return CoursePlanItemResponse{
		BaseUlid:      dto.BaseUlid{Ulid: item.Ulid},
		CoursePlanID:  encPlanID,
		CourseID:      encCourseID,
		Status:        item.Status,
		Remarks:       item.Remarks,
		Course:        courseResp,
		BaseTimestamp: dto.TimestampFromModel(item.CreatedAt, item.UpdatedAt, item.DeletedAt),
	}, nil
}

func NewCoursePlanItemListResponse(items []models.CoursePlanItem) ([]CoursePlanItemResponse, error) {
	res := make([]CoursePlanItemResponse, 0, len(items))
	for _, item := range items {
		mapped, err := NewCoursePlanItemResponse(item)
		if err != nil {
			return nil, err
		}
		res = append(res, mapped)
	}
	return res, nil
}

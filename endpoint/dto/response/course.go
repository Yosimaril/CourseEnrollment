package response

import (
	"yosimaril/CourseEnrollment/dto"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/utils/idcipher"
)

type CourseResponse struct {
	dto.BaseId

	Code    string `json:"code"`
	Name    string `json:"name"`
	Credits int    `json:"credits"`

	dto.BaseTimestamp
}

func NewCourseResponse(course models.Course) (CourseResponse, error) {
	encID, err := idcipher.EncryptID(idcipher.ScopeCourse, course.ID)
	if err != nil {
		return CourseResponse{}, err
	}

	return CourseResponse{
		BaseId:        dto.BaseId{ID: encID},
		Code:          course.Code,
		Name:          course.Name,
		Credits:       course.Credits,
		BaseTimestamp: dto.TimestampFromModel(course.CreatedAt, course.UpdatedAt, course.DeletedAt),
	}, nil
}

func NewCourseListResponse(courses []models.Course) ([]CourseResponse, error) {
	res := make([]CourseResponse, 0, len(courses))
	for _, course := range courses {
		item, err := NewCourseResponse(course)
		if err != nil {
			return nil, err
		}
		res = append(res, item)
	}
	return res, nil
}

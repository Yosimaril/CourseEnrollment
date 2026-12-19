package response

import (
	"yosimaril/CourseEnrollment/dto"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/utils/idcipher"
)

type StudentResponse struct {
	dto.BaseId

	Nrp        string `json:"nrp"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	MaxCredits int    `json:"max_credits"`

	dto.BaseTimestamp
}

func NewStudentResponse(student models.Student) (StudentResponse, error) {
	encID, err := idcipher.EncryptID(idcipher.ScopeStudent, student.ID)
	if err != nil {
		return StudentResponse{}, err
	}

	return StudentResponse{
		BaseId:        dto.BaseId{ID: encID},
		Nrp:           student.Nrp,
		Username:      student.Username,
		Email:         student.Email,
		MaxCredits:    student.MaxCredits,
		BaseTimestamp: dto.TimestampFromModel(student.CreatedAt, student.UpdatedAt, student.DeletedAt),
	}, nil
}

func NewStudentListResponse(students []models.Student) ([]StudentResponse, error) {
	res := make([]StudentResponse, 0, len(students))
	for _, student := range students {
		item, err := NewStudentResponse(student)
		if err != nil {
			return nil, err
		}
		res = append(res, item)
	}
	return res, nil
}

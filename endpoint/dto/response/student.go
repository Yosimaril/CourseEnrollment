package response

import "yosimaril/CourseEnrollment/dto"

type StudentResponse struct {
	dto.BaseId

	Nrp        string `json:"nrp"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	MaxCredits int    `json:"max_credits"`

	dto.BaseTimestamp
}

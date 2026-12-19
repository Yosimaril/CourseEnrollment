package response

import "yosimaril/CourseEnrollment/dto"

type AdminResponse struct {
	dto.BaseId
	dto.BaseUlid

	Username string `json:"username"`
	Email    string `json:"email"`

	dto.BaseTimestamp
}

package response

import "yosimaril/CourseEnrollment/dto"

type CourseResponse struct {
	dto.BaseId

	Code    string `json:"code"`
	Name    string `json:"name"`
	Credits int    `json:"credits"`

	dto.BaseTimestamp
}

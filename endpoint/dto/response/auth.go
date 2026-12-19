package response

import (
	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/dto"
)

type AuthUserResponse struct {
	dto.BaseId

	Ulid       *string            `json:"ulid,omitempty"`
	Username   string             `json:"username"`
	Email      string             `json:"email"`
	Role       constants.UserRole `json:"role"`
	Nrp        *string            `json:"nrp,omitempty"`
	MaxCredits *int               `json:"max_credits,omitempty"`

	dto.BaseTimestamp
}

type AuthResponse struct {
	Message string            `json:"message"`
	Token   string            `json:"token"`
	User    *AuthUserResponse `json:"user,omitempty"`
}

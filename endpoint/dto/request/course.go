package request

type CreateCourseRequest struct {
	Code    string `json:"code" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Credits int    `json:"credits" binding:"required"`
}

type UpdateCourseRequest struct {
	Code    *string `json:"code" binding:"omitempty"`
	Name    *string `json:"name" binding:"omitempty"`
	Credits *int    `json:"credits" binding:"omitempty"`
}

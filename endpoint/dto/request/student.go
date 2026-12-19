package request

type CreateStudentRequest struct {
	Nrp        string `json:"nrp" binding:"required,len=9"`
	Username   string `json:"username" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=6"`
	MaxCredits *int   `json:"max_credits" binding:"omitempty"`
}

type UpdateStudentRequest struct {
	Nrp        *string `json:"nrp" binding:"omitempty,len=9"`
	Username   *string `json:"username" binding:"omitempty"`
	Email      *string `json:"email" binding:"omitempty,email"`
	Password   *string `json:"password" binding:"omitempty,min=6"`
	MaxCredits *int    `json:"max_credits" binding:"omitempty"`
}

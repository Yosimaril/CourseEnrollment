package models

type Student struct {
	BaseId
	Nrp        string `json:"nrp" gorm:"size:9;not null;unique"`
	Username   string `json:"username" gorm:"size:255;not null;unique"`
	Email      string `json:"email" gorm:"size:255;not null;unique"`
	Password   string `json:"-" gorm:"size:255;not null"`
	MaxCredits int    `json:"max_credits" gorm:"not null;default:0"`

	BaseTimestamp

	CoursePlans []CoursePlan `json:"course_plans,omitempty" gorm:"foreignKey:StudentID"`
}

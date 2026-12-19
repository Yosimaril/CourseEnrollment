package models

type Course struct {
	BaseId
	Code    string `json:"code" gorm:"size:8;not null;unique"`
	Name    string `json:"name" gorm:"size:255;not null;unique"`
	Credits int    `json:"credits" gorm:"not null;default:0"`

	BaseTimestamp

	CoursePlanItems []CoursePlanItem `json:"course_plan_items,omitempty" gorm:"foreignKey:CourseID"`
}

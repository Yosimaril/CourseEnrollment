package response

import (
	"yosimaril/CourseEnrollment/dto"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/utils/idcipher"
)

type AdminResponse struct {
	dto.BaseId
	dto.BaseUlid

	Username string `json:"username"`
	Email    string `json:"email"`

	dto.BaseTimestamp
}

func NewAdminResponse(admin models.Admin) (AdminResponse, error) {
	encID, err := idcipher.EncryptID(idcipher.ScopeAdmin, admin.ID)
	if err != nil {
		return AdminResponse{}, err
	}

	return AdminResponse{
		BaseId:        dto.BaseId{ID: encID},
		BaseUlid:      dto.BaseUlid{Ulid: admin.Ulid},
		Username:      admin.Username,
		Email:         admin.Email,
		BaseTimestamp: dto.TimestampFromModel(admin.CreatedAt, admin.UpdatedAt, admin.DeletedAt),
	}, nil
}

func NewAdminListResponse(admins []models.Admin) ([]AdminResponse, error) {
	res := make([]AdminResponse, 0, len(admins))
	for _, admin := range admins {
		item, err := NewAdminResponse(admin)
		if err != nil {
			return nil, err
		}
		res = append(res, item)
	}
	return res, nil
}

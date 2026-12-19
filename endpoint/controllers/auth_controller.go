package controllers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/dto"
	"yosimaril/CourseEnrollment/dto/request"
	"yosimaril/CourseEnrollment/dto/response"
	"yosimaril/CourseEnrollment/i18n"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/repositories"
	"yosimaril/CourseEnrollment/utils/helpers"
	"yosimaril/CourseEnrollment/utils/idcipher"
	"yosimaril/CourseEnrollment/utils/token"
)

type AuthController struct{}

func (ac AuthController) Login(c *gin.Context) {
	lang := helpers.GetLang(c)
	var req request.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	adminRepo := repositories.AdminRepository{}
	if admin, err := adminRepo.GetByEmail(req.Email); err == nil {
		if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": i18n.T(lang, "auth.invalid_credentials")})
			return
		}

		tokenString, err := token.GenerateToken(admin.ID, constants.RoleAdmin)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_generate_token")})
			return
		}

		c.JSON(http.StatusOK, response.AuthResponse{
			Message: i18n.T(lang, "auth.login_successful"),
			Token:   tokenString,
		})
		return
	}

	studentRepo := repositories.StudentRepository{}
	student, err := studentRepo.GetByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": i18n.T(lang, "auth.invalid_credentials")})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(student.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": i18n.T(lang, "auth.invalid_credentials")})
		return
	}

	tokenString, err := token.GenerateToken(student.ID, constants.RoleStudent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_generate_token")})
		return
	}

	c.JSON(http.StatusOK, response.AuthResponse{
		Message: i18n.T(lang, "auth.login_successful"),
		Token:   tokenString,
	})
}

func (ac AuthController) Register(c *gin.Context) {
	lang := helpers.GetLang(c)
	var req request.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	adminRepo := repositories.AdminRepository{}
	studentRepo := repositories.StudentRepository{}

	if _, err := adminRepo.GetByEmail(req.Email); err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": i18n.T(lang, "auth.email_already_registered")})
		return
	}
	if _, err := studentRepo.GetByEmail(req.Email); err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": i18n.T(lang, "auth.email_already_registered")})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_hash_password")})
		return
	}

	if req.Role == constants.RoleAdmin {
		admin := models.Admin{
			Username: req.Username,
			Email:    req.Email,
			Password: string(hashedPassword),
		}

		if err := adminRepo.Create(&admin); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		repositories.InvalidateCachePrefixes("admin")

		tokenString, err := token.GenerateToken(admin.ID, constants.RoleAdmin)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_generate_token")})
			return
		}

		encID, err := idcipher.EncryptID(idcipher.ScopeAdmin, admin.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		ulid := admin.Ulid
		c.JSON(http.StatusCreated, response.AuthResponse{
			Message: i18n.T(lang, "auth.registration_successful"),
			Token:   tokenString,
			User: &response.AuthUserResponse{
				BaseId:   dto.BaseId{ID: encID},
				Ulid:     &ulid,
				Username: admin.Username,
				Email:    admin.Email,
				Role:     constants.RoleAdmin,
				BaseTimestamp: dto.TimestampFromModel(admin.CreatedAt, admin.UpdatedAt, admin.DeletedAt),
			},
		})
		return
	}

	if req.Nrp == nil || strings.TrimSpace(*req.Nrp) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "student.nrp_required")})
		return
	}

	nrp := strings.TrimSpace(*req.Nrp)
	if _, err := studentRepo.GetByNrp(nrp); err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": i18n.T(lang, "student.nrp_already_registered")})
		return
	}

	maxCredits := 0
	if req.MaxCredits != nil {
		maxCredits = *req.MaxCredits
	}

	student := models.Student{
		Nrp:        nrp,
		Username:   req.Username,
		Email:      req.Email,
		Password:   string(hashedPassword),
		MaxCredits: maxCredits,
	}

	if err := studentRepo.Create(&student); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("student")

	tokenString, err := token.GenerateToken(student.ID, constants.RoleStudent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_generate_token")})
		return
	}

	encID, err := idcipher.EncryptID(idcipher.ScopeStudent, student.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response.AuthResponse{
		Message: i18n.T(lang, "auth.registration_successful"),
		Token:   tokenString,
		User: &response.AuthUserResponse{
			BaseId:        dto.BaseId{ID: encID},
			Username:      student.Username,
			Email:         student.Email,
			Role:          constants.RoleStudent,
			Nrp:           &student.Nrp,
			MaxCredits:    &student.MaxCredits,
			BaseTimestamp: dto.TimestampFromModel(student.CreatedAt, student.UpdatedAt, student.DeletedAt),
		},
	})
}

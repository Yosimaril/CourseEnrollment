package controllers

import (
	"errors"
	"net/http"

	"yosimaril/CourseEnrollment/dto/request"
	"yosimaril/CourseEnrollment/dto/response"
	"yosimaril/CourseEnrollment/i18n"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/repositories"
	"yosimaril/CourseEnrollment/utils/helpers"
	"yosimaril/CourseEnrollment/utils/idcipher"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type StudentController struct{}

func (sc StudentController) GetAll(c *gin.Context) {
	username := c.Query("username")
	nrp := c.Query("nrp")

	repo := repositories.StudentRepository{}
	students, err := repo.GetAll(username, nrp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewStudentListResponse(students)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (sc StudentController) GetByID(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeStudent)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.StudentRepository{}
	student, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "student.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewStudentResponse(student)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (sc StudentController) Create(c *gin.Context) {
	lang := helpers.GetLang(c)
	var req request.CreateStudentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	repo := repositories.StudentRepository{}
	if _, err := repo.GetByEmail(req.Email); err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": i18n.T(lang, "auth.email_already_registered")})
		return
	}
	if _, err := repo.GetByNrp(req.Nrp); err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": i18n.T(lang, "student.nrp_already_registered")})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_hash_password")})
		return
	}

	maxCredits := 0
	if req.MaxCredits != nil {
		maxCredits = *req.MaxCredits
	}

	student := models.Student{
		Nrp:        req.Nrp,
		Username:   req.Username,
		Email:      req.Email,
		Password:   string(hashedPassword),
		MaxCredits: maxCredits,
	}

	if err := repo.Create(&student); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("student")

	res, err := response.NewStudentResponse(student)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (sc StudentController) Update(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeStudent)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.StudentRepository{}
	student, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "student.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	var req request.UpdateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if req.Nrp != nil {
		student.Nrp = *req.Nrp
	}
	if req.Username != nil {
		student.Username = *req.Username
	}
	if req.Email != nil {
		student.Email = *req.Email
	}
	if req.Password != nil {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_hash_password")})
			return
		}
		student.Password = string(hashedPassword)
	}
	if req.MaxCredits != nil {
		student.MaxCredits = *req.MaxCredits
	}

	if err := repo.Update(&student); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("student")

	res, err := response.NewStudentResponse(student)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (sc StudentController) Delete(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeStudent)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.StudentRepository{}
	if err := repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("student")
	c.JSON(http.StatusOK, gin.H{"message": i18n.T(lang, "student.deleted")})
}

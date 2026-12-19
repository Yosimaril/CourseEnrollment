package controllers

import (
	"errors"
	"net/http"

	"yosimaril/CourseEnrollment/dto/request"
	"yosimaril/CourseEnrollment/i18n"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/repositories"
	"yosimaril/CourseEnrollment/utils/helpers"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AdminController struct{}

func (ac AdminController) GetAll(c *gin.Context) {
	username := c.Query("username")

	repo := repositories.AdminRepository{}
	admins, err := repo.GetAll(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, admins)
}

func (ac AdminController) GetByID(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.AdminRepository{}
	admin, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "admin.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, admin)
}

func (ac AdminController) Create(c *gin.Context) {
	lang := helpers.GetLang(c)
	var req request.CreateAdminRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_hash_password")})
		return
	}

	admin := models.Admin{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	repo := repositories.AdminRepository{}
	if err := repo.Create(&admin); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("admin")
	c.JSON(http.StatusCreated, admin)
}

func (ac AdminController) Update(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.AdminRepository{}
	admin, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "admin.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	var req request.UpdateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if req.Username != nil {
		admin.Username = *req.Username
	}
	if req.Email != nil {
		admin.Email = *req.Email
	}
	if req.Password != nil {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": i18n.T(lang, "auth.failed_to_hash_password")})
			return
		}
		admin.Password = string(hashedPassword)
	}

	if err := repo.Update(&admin); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("admin")
	c.JSON(http.StatusOK, admin)
}

func (ac AdminController) Delete(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.AdminRepository{}
	if err := repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("admin")
	c.JSON(http.StatusOK, gin.H{"message": i18n.T(lang, "admin.deleted")})
}

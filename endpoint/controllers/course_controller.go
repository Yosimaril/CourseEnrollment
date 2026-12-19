package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"yosimaril/CourseEnrollment/dto/request"
	"yosimaril/CourseEnrollment/dto/response"
	"yosimaril/CourseEnrollment/i18n"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/repositories"
	"yosimaril/CourseEnrollment/utils/helpers"
	"yosimaril/CourseEnrollment/utils/idcipher"
)

type CourseController struct{}

func (cc CourseController) GetAll(c *gin.Context) {
	name := c.Query("name")

	repo := repositories.CourseRepository{}
	courses, err := repo.GetAll(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewCourseListResponse(courses)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cc CourseController) GetByID(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeCourse)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CourseRepository{}
	course, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewCourseResponse(course)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cc CourseController) Create(c *gin.Context) {
	var req request.CreateCourseRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	course := models.Course{
		Code:    req.Code,
		Name:    req.Name,
		Credits: req.Credits,
	}

	repo := repositories.CourseRepository{}
	if err := repo.Create(&course); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course")

	res, err := response.NewCourseResponse(course)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (cc CourseController) Update(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeCourse)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CourseRepository{}
	course, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	var req request.UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if req.Code != nil {
		course.Code = *req.Code
	}
	if req.Name != nil {
		course.Name = *req.Name
	}
	if req.Credits != nil {
		course.Credits = *req.Credits
	}

	if err := repo.Update(&course); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course")

	res, err := response.NewCourseResponse(course)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cc CourseController) Delete(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeCourse)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CourseRepository{}
	if err := repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course")
	c.JSON(http.StatusOK, gin.H{"message": i18n.T(lang, "course.deleted")})
}

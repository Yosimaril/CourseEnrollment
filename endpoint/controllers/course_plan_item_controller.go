package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"yosimaril/CourseEnrollment/constants"
	"yosimaril/CourseEnrollment/dto/request"
	"yosimaril/CourseEnrollment/dto/response"
	"yosimaril/CourseEnrollment/i18n"
	"yosimaril/CourseEnrollment/models"
	"yosimaril/CourseEnrollment/repositories"
	"yosimaril/CourseEnrollment/utils/helpers"
	"yosimaril/CourseEnrollment/utils/idcipher"
	"yosimaril/CourseEnrollment/utils/token"
)

type CoursePlanItemController struct{}

func totalCoursePlanCredits(items []models.CoursePlanItem) int {
	total := 0
	for _, item := range items {
		total += item.Course.Credits
	}
	return total
}

func exceedsCoursePlanCreditLimit(maxCredits int, items []models.CoursePlanItem, additionalCredits int) bool {
	if maxCredits <= 0 {
		return false
	}
	return totalCoursePlanCredits(items)+additionalCredits > maxCredits
}

func (cpc CoursePlanItemController) GetAll(c *gin.Context) {
	lang := helpers.GetLang(c)
	var coursePlanID, courseID uint
	var err error

	if c.Query("course_plan_id") != "" {
		coursePlanID, err = helpers.ParseEncryptedIDQuery(c, "course_plan_id", idcipher.ScopeCoursePlan)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
			return
		}
	}

	if c.Query("course_id") != "" {
		courseID, err = helpers.ParseEncryptedIDQuery(c, "course_id", idcipher.ScopeCourse)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
			return
		}
	}

	repo := repositories.CoursePlanItemRepository{}
	coursePlanItems, err := repo.GetAll(coursePlanID, courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewCoursePlanItemListResponse(coursePlanItems)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanItemController) GetByID(c *gin.Context) {
	lang := helpers.GetLang(c)

	coursePlanID, err := helpers.ParseEncryptedIDParam(c, "course_plan_id", idcipher.ScopeCoursePlan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	courseID, err := helpers.ParseEncryptedIDParam(c, "course_id", idcipher.ScopeCourse)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CoursePlanItemRepository{}
	coursePlanItem, err := repo.GetByID(coursePlanID, courseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan_item.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewCoursePlanItemResponse(coursePlanItem)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanItemController) Create(c *gin.Context) {
	lang := helpers.GetLang(c)
	var req request.CreateCoursePlanItemRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	coursePlanID, err := idcipher.DecryptID(idcipher.ScopeCoursePlan, req.CoursePlanID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	courseID, err := idcipher.DecryptID(idcipher.ScopeCourse, req.CourseID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	courseRepo := repositories.CourseRepository{}
	course, err := courseRepo.GetByID(courseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	coursePlanRepo := repositories.CoursePlanRepository{}
	coursePlan, err := coursePlanRepo.GetByID(coursePlanID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	if exceedsCoursePlanCreditLimit(coursePlan.Student.MaxCredits, coursePlan.Items, course.Credits) {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "course_plan.credit_limit_exceeded")})
		return
	}

	coursePlanItem := models.CoursePlanItem{
		CoursePlanID: coursePlanID,
		CourseID:     courseID,
		Status:       req.Status,
		Remarks:      req.Remarks,
	}

	repo := repositories.CoursePlanItemRepository{}
	if err := repo.Create(&coursePlanItem); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")

	res, err := response.NewCoursePlanItemResponse(coursePlanItem)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (cpc CoursePlanItemController) AddToPickedCourses(c *gin.Context) {
	lang := helpers.GetLang(c)
	claimsValue, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": i18n.T(lang, "errors.unauthorized")})
		return
	}

	claims, ok := claimsValue.(*token.Claims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": i18n.T(lang, "errors.unauthorized")})
		return
	}

	if claims.UserRole != constants.RoleStudent {
		c.JSON(http.StatusForbidden, gin.H{"message": i18n.T(lang, "errors.forbidden")})
		return
	}

	var req request.PickCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	courseID, err := idcipher.DecryptID(idcipher.ScopeCourse, req.CourseID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	courseRepo := repositories.CourseRepository{}
	course, err := courseRepo.GetByID(courseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	studentRepo := repositories.StudentRepository{}
	student, err := studentRepo.GetByID(claims.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	coursePlanRepo := repositories.CoursePlanRepository{}
	coursePlan, err := coursePlanRepo.GetDraftByStudent(claims.UserID)
	planExists := err == nil
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	if planExists {
		repo := repositories.CoursePlanItemRepository{}
		_, err = repo.GetByID(coursePlan.ID, courseID)
		if err == nil {
			c.JSON(http.StatusConflict, gin.H{"message": i18n.T(lang, "course_plan_item.already_added")})
			return
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
	}

	if exceedsCoursePlanCreditLimit(student.MaxCredits, coursePlan.Items, course.Credits) {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "course_plan.credit_limit_exceeded")})
		return
	}

	if !planExists {
		newCoursePlan := models.CoursePlan{
			StudentID: claims.UserID,
			Status:    constants.CoursePlanDraft,
		}

		if err := coursePlanRepo.Create(&newCoursePlan); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		coursePlan = newCoursePlan
	}

	repo := repositories.CoursePlanItemRepository{}
	coursePlanItem := models.CoursePlanItem{
		CoursePlanID: coursePlan.ID,
		CourseID:     courseID,
		Status:       constants.CoursePlanItemPending,
	}

	if err := repo.Create(&coursePlanItem); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")

	res, err := response.NewCoursePlanItemResponse(coursePlanItem)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (cpc CoursePlanItemController) DeleteFromPickedCourses(c *gin.Context) {
	lang := helpers.GetLang(c)
	claimsValue, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": i18n.T(lang, "errors.unauthorized")})
		return
	}

	claims, ok := claimsValue.(*token.Claims)
	if !ok || claims.UserRole != constants.RoleStudent {
		c.JSON(http.StatusForbidden, gin.H{"message": i18n.T(lang, "errors.forbidden")})
		return
	}

	courseID, err := helpers.ParseEncryptedIDParam(c, "course_id", idcipher.ScopeCourse)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	coursePlanRepo := repositories.CoursePlanRepository{}
	coursePlan, err := coursePlanRepo.GetDraftByStudent(claims.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan.not_found")})
		return
	}

	repo := repositories.CoursePlanItemRepository{}
	if err := repo.Delete(coursePlan.ID, courseID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")
	c.JSON(http.StatusOK, gin.H{"message": i18n.T(lang, "course_plan_item.deleted")})
}

func (cpc CoursePlanItemController) Update(c *gin.Context) {
	lang := helpers.GetLang(c)

	coursePlanID, err := helpers.ParseEncryptedIDParam(c, "course_plan_id", idcipher.ScopeCoursePlan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	courseID, err := helpers.ParseEncryptedIDParam(c, "course_id", idcipher.ScopeCourse)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CoursePlanItemRepository{}
	coursePlanItem, err := repo.GetByID(coursePlanID, courseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan_item.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	var req request.UpdateCoursePlanItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if req.Status != nil {
		coursePlanItem.Status = *req.Status
	}
	if req.Remarks != nil {
		coursePlanItem.Remarks = req.Remarks
	}

	if err := repo.Update(&coursePlanItem); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")

	res, err := response.NewCoursePlanItemResponse(coursePlanItem)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanItemController) Delete(c *gin.Context) {
	lang := helpers.GetLang(c)

	coursePlanID, err := helpers.ParseEncryptedIDParam(c, "course_plan_id", idcipher.ScopeCoursePlan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	courseID, err := helpers.ParseEncryptedIDParam(c, "course_id", idcipher.ScopeCourse)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CoursePlanItemRepository{}
	if err := repo.Delete(coursePlanID, courseID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")
	c.JSON(http.StatusOK, gin.H{"message": i18n.T(lang, "course_plan_item.deleted")})
}

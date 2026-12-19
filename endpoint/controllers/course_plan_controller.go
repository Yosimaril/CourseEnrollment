package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"yosimaril/CourseEnrollment/config"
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

type CoursePlanController struct{}

func (cpc CoursePlanController) GetAll(c *gin.Context) {
	lang := helpers.GetLang(c)
	var studentID uint
	status := c.Query("status")

	if c.Query("student_id") != "" {
		parsedID, err := helpers.ParseEncryptedIDQuery(c, "student_id", idcipher.ScopeStudent)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
			return
		}
		studentID = parsedID
	}

	repo := repositories.CoursePlanRepository{}
	coursePlans, err := repo.GetAll(studentID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewCoursePlanListResponse(coursePlans)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanController) GetCurrentCoursePlan(c *gin.Context) {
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

	repo := repositories.CoursePlanRepository{}
	coursePlan, err := repo.GetDraftByStudent(claims.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan.not_found")})
		return
	}

	res, err := response.NewCoursePlanResponse(coursePlan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanController) GetCoursePlans(c *gin.Context) {
	lang := helpers.GetLang(c)
	claimsValue, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": i18n.T(lang, "errors.unauthorized")})
		return
	}

	claims, ok := claimsValue.(*token.Claims)
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"message": i18n.T(lang, "errors.forbidden")})
		return
	}

	repo := repositories.CoursePlanRepository{}
	coursePlans, err := repo.GetAll(claims.UserID, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewCoursePlanListResponse(coursePlans)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanController) SubmitCurrentCoursePlan(c *gin.Context) {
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

	repo := repositories.CoursePlanRepository{}
	coursePlan, err := repo.GetDraftByStudent(claims.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan.not_found")})
		return
	}

	if len(coursePlan.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "course_plan.empty")})
		return
	}

	coursePlan.Status = constants.CoursePlanSubmitted
	if err := repo.Update(&coursePlan); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")

	res, err := response.NewCoursePlanResponse(coursePlan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanController) CancelCoursePlan(c *gin.Context) {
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

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeCoursePlan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CoursePlanRepository{}
	coursePlan, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	if coursePlan.StudentID != claims.UserID {
		c.JSON(http.StatusForbidden, gin.H{"message": i18n.T(lang, "errors.forbidden")})
		return
	}

	if coursePlan.Status == constants.CoursePlanApproved {
		c.JSON(http.StatusForbidden, gin.H{"message": i18n.T(lang, "course_plan.approved_cannot_cancel")})
		return
	}

	if err := repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")
	c.JSON(http.StatusOK, gin.H{"message": i18n.T(lang, "course_plan.cancelled")})
}

func (cpc CoursePlanController) ReviewCoursePlan(c *gin.Context) {
	lang := helpers.GetLang(c)
	var req request.ReviewCoursePlanRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeCoursePlan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	decryptedCourseIDs, err := idcipher.DecryptIDs(idcipher.ScopeCourse, req.CourseIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CoursePlanRepository{}
	coursePlan, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	if len(decryptedCourseIDs) == 0 {
		for i := range coursePlan.Items {
			coursePlan.Items[i].Status = req.ItemStatus
		}
	} else {
		selected := map[uint]struct{}{}
		for _, courseID := range decryptedCourseIDs {
			selected[courseID] = struct{}{}
		}
		for i := range coursePlan.Items {
			if _, ok := selected[coursePlan.Items[i].CourseID]; ok {
				coursePlan.Items[i].Status = req.ItemStatus
			}
		}
	}

	approvedCount := 0
	rejectedCount := 0

	for _, item := range coursePlan.Items {
		switch item.Status {
		case constants.CoursePlanItemApproved:
			approvedCount++
		case constants.CoursePlanItemRejected:
			rejectedCount++
		}
	}

	switch {
	case len(coursePlan.Items) == 0:
		coursePlan.Status = constants.CoursePlanDraft
	case approvedCount == len(coursePlan.Items):
		coursePlan.Status = constants.CoursePlanApproved
	case rejectedCount == len(coursePlan.Items):
		coursePlan.Status = constants.CoursePlanRejected
	case approvedCount == 0 && rejectedCount == 0:
		coursePlan.Status = constants.CoursePlanSubmitted
	default:
		coursePlan.Status = constants.CoursePlanPartiallyApproved
	}

	if err := repo.Update(&coursePlan); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	for i := range coursePlan.Items {
		item := coursePlan.Items[i]
		if err := config.DB.Model(&models.CoursePlanItem{}).Where("course_plan_id = ? AND course_id = ?", coursePlan.ID, item.CourseID).Updates(map[string]any{"status": item.Status}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
	}

	repositories.InvalidateCachePrefixes("course_plan_item")

	updatedPlan, err := repo.GetByID(coursePlan.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewCoursePlanResponse(updatedPlan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanController) GetByID(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeCoursePlan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CoursePlanRepository{}
	coursePlan, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	res, err := response.NewCoursePlanResponse(coursePlan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanController) Create(c *gin.Context) {
	lang := helpers.GetLang(c)
	var req request.CreateCoursePlanRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	studentID, err := idcipher.DecryptID(idcipher.ScopeStudent, req.StudentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	coursePlan := models.CoursePlan{
		StudentID: studentID,
		Status:    req.Status,
	}

	repo := repositories.CoursePlanRepository{}
	if err := repo.Create(&coursePlan); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")

	res, err := response.NewCoursePlanResponse(coursePlan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (cpc CoursePlanController) Update(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeCoursePlan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CoursePlanRepository{}
	coursePlan, err := repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": i18n.T(lang, "course_plan.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	var req request.UpdateCoursePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if req.StudentID != nil {
		studentID, err := idcipher.DecryptID(idcipher.ScopeStudent, *req.StudentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
			return
		}
		coursePlan.StudentID = studentID
	}
	if req.Status != nil {
		coursePlan.Status = *req.Status
	}

	if err := repo.Update(&coursePlan); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")

	res, err := response.NewCoursePlanResponse(coursePlan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (cpc CoursePlanController) Delete(c *gin.Context) {
	lang := helpers.GetLang(c)

	id, err := helpers.ParseEncryptedIDParam(c, "id", idcipher.ScopeCoursePlan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": i18n.T(lang, "errors.invalid_id")})
		return
	}

	repo := repositories.CoursePlanRepository{}
	if err := repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	repositories.InvalidateCachePrefixes("course_plan_item")
	c.JSON(http.StatusOK, gin.H{"message": i18n.T(lang, "course_plan.deleted")})
}

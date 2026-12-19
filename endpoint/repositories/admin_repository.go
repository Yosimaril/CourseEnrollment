package repositories

import (
	"encoding/json"
	"fmt"
	"time"

	"yosimaril/CourseEnrollment/config"
	"yosimaril/CourseEnrollment/models"
)

type AdminRepository struct{}

func (r *AdminRepository) GetAll(username string) ([]models.Admin, error) {
	var admins []models.Admin

	cacheKey := "admin"
	if username != "" {
		cacheKey += ":" + username
	}

	if cached, err := config.Redis.Get(config.Ctx, cacheKey).Result(); err == nil {
		fmt.Println("[Redis] CACHE HIT")
		if err := json.Unmarshal([]byte(cached), &admins); err == nil {
			return admins, nil
		}
	}

	fmt.Println("[Redis] CACHE MISS")

	db := config.DB
	if username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}

	if err := db.Find(&admins).Error; err != nil {
		return nil, err
	}

	if data, err := json.Marshal(admins); err == nil {
		config.Redis.Set(config.Ctx, cacheKey, data, time.Minute)
	}

	return admins, nil
}

func (r *AdminRepository) GetByID(id uint) (models.Admin, error) {
	var admin models.Admin

	cacheKey := fmt.Sprintf("admin:%d", id)
	if cached, err := config.Redis.Get(config.Ctx, cacheKey).Result(); err == nil {
		fmt.Println("[Redis] CACHE HIT")
		if err := json.Unmarshal([]byte(cached), &admin); err == nil {
			return admin, nil
		}
	}

	fmt.Println("[Redis] CACHE MISS")

	if err := config.DB.First(&admin, "id = ?", id).Error; err != nil {
		return admin, err
	}

	if data, err := json.Marshal(admin); err == nil {
		config.Redis.Set(config.Ctx, cacheKey, data, time.Minute)
	}

	return admin, nil
}

func (r *AdminRepository) GetByEmail(email string) (models.Admin, error) {
	var admin models.Admin

	cacheKey := "admin:email:" + email
	if cached, err := config.Redis.Get(config.Ctx, cacheKey).Result(); err == nil {
		fmt.Println("[Redis] CACHE HIT")
		if err := json.Unmarshal([]byte(cached), &admin); err == nil {
			return admin, nil
		}
	}

	fmt.Println("[Redis] CACHE MISS")

	if err := config.DB.Where("email = ?", email).First(&admin).Error; err != nil {
		return admin, err
	}

	if data, err := json.Marshal(admin); err == nil {
		config.Redis.Set(config.Ctx, cacheKey, data, time.Minute)
	}

	return admin, nil
}

func (r *AdminRepository) Create(admin *models.Admin) error {
	return config.DB.Create(admin).Error
}

func (r *AdminRepository) Update(admin *models.Admin) error {
	return config.DB.Updates(admin).Error
}

func (r *AdminRepository) Delete(id uint) error {
	return config.DB.Delete(&models.Admin{}, id).Error
}

package repositories

import (
	"encoding/json"
	"fmt"
	"time"

	"yosimaril/CourseEnrollment/config"
	"yosimaril/CourseEnrollment/models"
)

type StudentRepository struct{}

func (r *StudentRepository) GetAll(username, nrp string) ([]models.Student, error) {
	var students []models.Student

	cacheKey := "student"
	if username != "" {
		cacheKey += ":username=" + username
	}
	if nrp != "" {
		cacheKey += ":nrp=" + nrp
	}

	if cached, err := config.Redis.Get(config.Ctx, cacheKey).Result(); err == nil {
		fmt.Println("[Redis] CACHE HIT for students")
		if err := json.Unmarshal([]byte(cached), &students); err == nil {
			return students, nil
		}
	}

	fmt.Println("[Redis] CACHE MISS for students")

	db := config.DB
	if username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}
	if nrp != "" {
		db = db.Where("nrp LIKE ?", "%"+nrp+"%")
	}

	if err := db.Find(&students).Error; err != nil {
		return nil, err
	}

	if data, err := json.Marshal(students); err == nil {
		config.Redis.Set(config.Ctx, cacheKey, data, time.Minute)
	}

	return students, nil
}

func (r *StudentRepository) GetByID(id uint) (models.Student, error) {
	var student models.Student

	cacheKey := fmt.Sprintf("student:%d", id)
	if cached, err := config.Redis.Get(config.Ctx, cacheKey).Result(); err == nil {
		fmt.Println("[Redis] CACHE HIT")
		if err := json.Unmarshal([]byte(cached), &student); err == nil {
			return student, nil
		}
	}

	fmt.Println("[Redis] CACHE MISS")

	if err := config.DB.First(&student, "id = ?", id).Error; err != nil {
		return student, err
	}

	if data, err := json.Marshal(student); err == nil {
		config.Redis.Set(config.Ctx, cacheKey, data, time.Minute)
	}

	return student, nil
}

func (r *StudentRepository) GetByEmail(email string) (models.Student, error) {
	var student models.Student

	cacheKey := "student:email:" + email
	if cached, err := config.Redis.Get(config.Ctx, cacheKey).Result(); err == nil {
		fmt.Println("[Redis] CACHE HIT")
		if err := json.Unmarshal([]byte(cached), &student); err == nil {
			return student, nil
		}
	}

	fmt.Println("[Redis] CACHE MISS")

	if err := config.DB.Where("email = ?", email).First(&student).Error; err != nil {
		return student, err
	}

	if data, err := json.Marshal(student); err == nil {
		config.Redis.Set(config.Ctx, cacheKey, data, time.Minute)
	}

	return student, nil
}

func (r *StudentRepository) GetByNrp(nrp string) (models.Student, error) {
	var student models.Student
	err := config.DB.Where("nrp = ?", nrp).First(&student).Error
	return student, err
}

func (r *StudentRepository) Create(student *models.Student) error {
	return config.DB.Create(student).Error
}

func (r *StudentRepository) Update(student *models.Student) error {
	return config.DB.Updates(student).Error
}

func (r *StudentRepository) Delete(id uint) error {
	return config.DB.Delete(&models.Student{}, id).Error
}

package repositories

import (
	"go-app/internal/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}
func (r *UserRepository) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}
func (r *UserRepository) GetUserByID(id uint) (*models.User, error) {
	var user models.User	
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
func (r *UserRepository) UpdateUser(user *models.User) error {
	return r.db.Save(user).Error
}
func (r *UserRepository) DeleteUser(id uint) error{

	return r.db.Delete(&models.User{}, id).Error
}


func (r *UserRepository) ListUsers() ([]models.User, error) {
	var users []models.User
	if err := r.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

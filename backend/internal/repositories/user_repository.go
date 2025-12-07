package repositories

import (
	"rag_chatbot_go/internal/models"

	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetOrCreate(email string) (*models.User, error) {
	var user models.User
	result := r.db.FirstOrCreate(&user, models.User{Email: email})
	return &user, result.Error
}

func (r *userRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

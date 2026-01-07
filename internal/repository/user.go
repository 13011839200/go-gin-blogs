package repository

import (
	"go-gin-blogs/internal/model"
	"go-gin-blogs/pkg/db"

	"gorm.io/gorm"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

// ExistByUsername 检查用户名是否存在
func (r *UserRepository) ExistByUsername(username string) (bool, error) {
	var count int64
	err := db.DB.Model(&model.User{}).Where("username = ?", username).Count(&count).Error
	return count > 0, err
}

// Create 创建用户
func (r *UserRepository) Create(user *model.User) error {
	return db.DB.Create(user).Error
}

// GetByUsername 根据用户名查询用户
func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := db.DB.Where("username = ?", username).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return &user, nil // 返回空用户（ID=0）
	}
	return &user, err
}

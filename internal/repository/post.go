package repository

import (
	"go-gin-blogs/internal/model"
	"go-gin-blogs/pkg/db"
	"time"

	"gorm.io/gorm"
)

type PostRepository struct{}

func NewPostRepository() *PostRepository {
	return &PostRepository{}
}

// Create 创建文章
func (r *PostRepository) Create(post *model.Post) error {
	return db.DB.Create(post).Error
}

// GetList 获取文章列表
func (r *PostRepository) GetList() ([]model.Post, error) {
	var posts []model.Post
	err := db.DB.Find(&posts).Error
	return posts, err
}

// GetByID 根据ID查询文章
func (r *PostRepository) GetByID(id uint) (*model.Post, error) {
	var post model.Post
	err := db.DB.Preload("Comments").First(&post, id).Error
	if err == gorm.ErrRecordNotFound {
		return &post, nil
	}
	return &post, err
}

// Update 更新文章
func (r *PostRepository) Update(post *model.Post) error {
	return db.DB.Model(&model.Post{}).Where("id = ?", post.ID).Updates(map[string]interface{}{
		"title":      post.Title,
		"content":    post.Content,
		"updated_at": time.Now(),
	}).Error
}

// Delete 删除文章
func (r *PostRepository) Delete(id uint) error {
	return db.DB.Delete(&model.Post{}, id).Error
}

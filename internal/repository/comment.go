package repository

import (
	"go-gin-blogs/internal/model"
	"go-gin-blogs/pkg/db"
)

type CommentRepository struct{}

func NewCommentRepository() *CommentRepository {
	return &CommentRepository{}
}

// Create 创建评论
func (r *CommentRepository) Create(comment *model.Comment) error {
	return db.DB.Create(comment).Error
}

// GetListByPostID 根据文章ID查询评论列表
func (r *CommentRepository) GetListByPostID(postID uint) ([]model.Comment, error) {
	var comments []model.Comment
	err := db.DB.Where("post_id = ?", postID).Find(&comments).Error
	return comments, err
}

// 清空文章评论
func (r *CommentRepository) ClearCommentsByPostId(postID uint) error {
	return db.DB.Where("post_id = ?", postID).Delete(&model.Comment{}).Error
}

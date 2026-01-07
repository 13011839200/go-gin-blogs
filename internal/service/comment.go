package service

import (
	"errors"
	"go-gin-blogs/internal/model"
	"go-gin-blogs/internal/repository"
)

type CommentService struct {
	commentRepo *repository.CommentRepository
	postRepo    *repository.PostRepository
}

func NewCommentService() *CommentService {
	return &CommentService{
		commentRepo: repository.NewCommentRepository(),
		postRepo:    repository.NewPostRepository(),
	}
}

// Create 创建评论
func (s *CommentService) Create(comment *model.Comment) error {
	// 检查文章是否存在
	post, err := s.postRepo.GetByID(comment.PostID)
	if err != nil {
		return err
	}
	if post.ID == 0 {
		return errors.New("文章不存在")
	}
	return s.commentRepo.Create(comment)
}

// GetListByPostID 根据文章ID查询评论列表
func (s *CommentService) GetListByPostID(postID uint) ([]model.Comment, error) {
	return s.commentRepo.GetListByPostID(postID)
}

// 清空文章评论
func (s *CommentService) ClearCommentsByPostId(PostID uint) error {
	return s.commentRepo.ClearCommentsByPostId(PostID)
}

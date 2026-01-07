package service

import (
	"errors"
	"go-gin-blogs/internal/model"
	"go-gin-blogs/internal/repository"
)

type PostService struct {
	postRepo *repository.PostRepository
}

func NewPostService() *PostService {
	return &PostService{
		postRepo: repository.NewPostRepository(),
	}
}

// Create 创建文章
func (s *PostService) Create(post *model.Post) error {
	return s.postRepo.Create(post)
}

// GetList 获取文章列表
func (s *PostService) GetList() ([]model.Post, error) {
	return s.postRepo.GetList()
}

// GetByID 获取单篇文章
func (s *PostService) GetByID(id uint) (*model.Post, error) {
	post, err := s.postRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if post.ID == 0 {
		return nil, errors.New("文章不存在")
	}
	return post, nil
}

// Update 更新文章
func (s *PostService) Update(post *model.Post, userID uint) error {
	// 检查文章是否存在
	existPost, err := s.postRepo.GetByID(post.ID)
	if err != nil {
		return err
	}
	if existPost.ID == 0 {
		return errors.New("文章不存在")
	}
	// 检查权限
	if existPost.UserID != userID {
		return errors.New("无权限修改该文章")
	}
	// 更新
	return s.postRepo.Update(post)
}

// Delete 删除文章
func (s *PostService) Delete(id, userID uint) error {
	// 检查文章是否存在
	post, err := s.postRepo.GetByID(id)
	if err != nil {
		return err
	}
	if post.ID == 0 {
		return errors.New("文章不存在")
	}
	// 检查权限
	if post.UserID != userID {
		return errors.New("无权限删除该文章")
	}
	return s.postRepo.Delete(id)
}

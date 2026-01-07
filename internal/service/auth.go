package service

import (
	"errors"
	"go-gin-blogs/internal/model"
	"go-gin-blogs/internal/repository"
	"go-gin-blogs/pkg/util"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: repository.NewUserRepository(),
	}
}

// Register 用户注册
func (s *AuthService) Register(username, password, email string) error {
	// 检查用户是否存在
	exist, err := s.userRepo.ExistByUsername(username)
	if err != nil {
		return err
	}
	if exist {
		return errors.New("用户名已存在")
	}
	// 密码加密
	hashPwd, err := util.HashPassword(password)
	if err != nil {
		return err
	}
	// 创建用户
	user := &model.User{
		Username: username,
		Password: hashPwd,
		Email:    email,
	}
	return s.userRepo.Create(user)
}

// Login 用户登录
func (s *AuthService) Login(username, password string) (*model.User, error) {
	// 查询用户
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, err
	}
	if user.ID == 0 {
		return nil, errors.New("用户不存在")
	}
	// 验证密码
	if !util.CheckPassword(user.Password, password) {
		return nil, errors.New("密码错误")
	}
	return user, nil
}

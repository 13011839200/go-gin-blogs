package handler

import (
	"github.com/gin-gonic/gin"
	"go-gin-blogs/api/dto"
	"go-gin-blogs/internal/service"
	"go-gin-blogs/pkg/jwt"
	"go-gin-blogs/pkg/util"
	"net/http"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService: service.NewAuthService(),
	}
}

// Register 注册接口
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, util.CodeParamErr, "参数错误: "+err.Error())
		return
	}
	err := h.authService.Register(req.Username, req.Password, req.Email)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, nil)
}

// Login 登录接口
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, util.CodeParamErr, "参数错误: "+err.Error())
		return
	}
	user, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		util.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	// 生成JWT
	token, err := jwt.GenerateToken(user.ID, user.Username)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "生成token失败: "+err.Error())
		return
	}
	util.Success(c, gin.H{"token": token})
}

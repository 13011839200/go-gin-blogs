package handler

import (
	"github.com/gin-gonic/gin"
	"go-gin-blogs/api/dto"
	"go-gin-blogs/internal/model"
	"go-gin-blogs/internal/service"
	"go-gin-blogs/pkg/util"
	"gorm.io/gorm"

	"net/http"
	"strconv"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler() *PostHandler {
	return &PostHandler{
		postService: service.NewPostService(),
	}
}

// Create 创建文章
func (h *PostHandler) Create(c *gin.Context) {
	var req dto.PostCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, util.CodeParamErr, "参数错误: "+err.Error())
		return
	}
	// 获取当前用户ID
	userID, _ := c.Get("userID")
	post := &model.Post{
		Title:   req.Title,
		Content: req.Content,
		UserID:  userID.(uint),
	}
	err := h.postService.Create(post)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, post)
}

// GetList 获取文章列表
func (h *PostHandler) GetList(c *gin.Context) {
	posts, err := h.postService.GetList()
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, posts)
}

// GetByID 获取单篇文章
func (h *PostHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		util.Error(c, util.CodeParamErr, "无效的文章ID")
		return
	}
	post, err := h.postService.GetByID(uint(id))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, post)
}

// Update 更新文章
func (h *PostHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		util.Error(c, util.CodeParamErr, "无效的文章ID")
		return
	}
	var req dto.PostUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, util.CodeParamErr, "参数错误: "+err.Error())
		return
	}
	// 获取当前用户ID
	userID, _ := c.Get("userID")
	post := &model.Post{
		Model:   gorm.Model{ID: uint(id)},
		Title:   req.Title,
		Content: req.Content,
	}
	err = h.postService.Update(post, userID.(uint))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, nil)
}

// Delete 删除文章
func (h *PostHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		util.Error(c, util.CodeParamErr, "无效的文章ID")
		return
	}
	// 获取当前用户ID
	userID, _ := c.Get("userID")
	err = h.postService.Delete(uint(id), userID.(uint))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, nil)
}

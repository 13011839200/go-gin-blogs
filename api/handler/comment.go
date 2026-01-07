package handler

import (
	"go-gin-blogs/api/dto"
	"go-gin-blogs/internal/model"
	"go-gin-blogs/internal/service"
	"go-gin-blogs/pkg/util"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentHandler struct {
	commentService *service.CommentService
}

func NewCommentHandler() *CommentHandler {
	return &CommentHandler{
		commentService: service.NewCommentService(),
	}
}

// 创建评论
func (h *CommentHandler) Create(c *gin.Context) {
	postIDStr := c.Param("post_id")
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		util.Error(c, util.CodeParamErr, "无效的文章ID")
		return
	}

	var req dto.CommentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, util.CodeParamErr, "参数错误: "+err.Error())
		return
	}

	// 获取当前用户ID
	userID, _ := c.Get("userID")
	comment := &model.Comment{
		Content: req.Content,
		UserID:  userID.(uint),
		PostID:  uint(postID),
	}

	err = h.commentService.Create(comment)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	util.Success(c, comment)
}

// 获取文章评论列表
func (h *CommentHandler) GetList(c *gin.Context) {
	postIDStr := c.Param("post_id")
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		util.Error(c, util.CodeParamErr, "无效的文章ID")
		return
	}

	comments, err := h.commentService.GetListByPostID(uint(postID))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	util.Success(c, comments)
}

// 清空文章评论
func (h *CommentHandler) ClearCommentsByPostId(c *gin.Context) {
	postIDStr := c.Param("post_id")
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	err = h.commentService.ClearCommentsByPostId(uint(postID))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, nil)
}

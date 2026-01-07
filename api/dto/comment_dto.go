package dto

// CommentCreateRequest 创建评论请求
type CommentCreateRequest struct {
	Content string `json:"content" binding:"required,min=1"`
}

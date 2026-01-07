package dto

// PostCreateRequest 创建文章请求
type PostCreateRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required"`
}

// PostUpdateRequest 更新文章请求
type PostUpdateRequest struct {
	Title   string `json:"title" binding:"omitempty,min=1,max=200"`
	Content string `json:"content" binding:"omitempty"`
}

package request

// CreatePostRequest 创建文章请求
type CreatePostRequest struct {
	Title   string `json:"title" binding:"required,max=200" example:"文章标题"`
	Content string `json:"content" binding:"required" example:"文章正文内容"`
}

// UpdatePostRequest 更新文章请求
type UpdatePostRequest struct {
	Title   string `json:"title" binding:"omitempty,max=200" example:"修改后的标题"`
	Content string `json:"content" binding:"omitempty" example:"修改后的内容"`
}

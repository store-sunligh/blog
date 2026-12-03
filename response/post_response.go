package response

import (
	"blog/models"
	"time"
)

// PostResponse 文章响应结构（组装了作者信息）
type PostResponse struct {
	ID        uint      `json:"id" example:"1"`
	Title     string    `json:"title" example:"文章标题"`
	Content   string    `json:"content" example:"文章正文内容"`
	Author    UserInfo  `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type PostListResponse struct {
	List     []*PostResponse `json:"list"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// 辅助函数：将 Model 转换为 Response DTO
func ToPostResponse(post *models.Post) *PostResponse {
	return &PostResponse{
		ID:      post.ID,
		Title:   post.Title,
		Content: post.Content,
		Author: UserInfo{
			ID:    post.User.ID,
			Name:  post.User.Name,
			Email: post.User.Email,
		},
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	}
}

package response

import (
	"blog/models"
	"time"
)

// CommentResponse 评论响应结构
type CommentResponse struct {
	ID        uint      `json:"id" example:"1"`
	Content   string    `json:"content" example:"写得很好！"`
	Author    UserInfo  `json:"author"`
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
}
type CommentListResponse struct {
	List     []*CommentResponse `json:"list"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// ToCommentResponse 将 Comment Model 转为 Response DTO
func ToCommentResponse(comment *models.Comment) *CommentResponse {
	return &CommentResponse{
		ID:      comment.ID,
		Content: comment.Content,
		Author: UserInfo{
			ID:    comment.User.ID,
			Name:  comment.User.Name,
			Email: comment.User.Email,
		},
		CreatedAt: comment.CreatedAt,
	}
}

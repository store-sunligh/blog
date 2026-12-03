package request

type CreateCommentRequest struct {
	Content string `json:"content" binding:"required,max=1000" example:"写得很好！"`
}

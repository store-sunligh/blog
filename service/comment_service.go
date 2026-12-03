package service

import (
	"blog/apperr"
	"blog/models"
	"blog/repository"
	"blog/request"
)

type commentService struct {
	commentRepo *repository.CommentRepository
	postRepo    *repository.PostRepository
}

type CommentService interface {
	CreateComment(userID uint, postID uint, req *request.CreateCommentRequest) (*models.Comment, error)
	GetCommentsByPostID(postID uint, page, pageSize int) ([]models.Comment, int64, error)
}

func NewCommentService(commentRepo *repository.CommentRepository, postRepo *repository.PostRepository) CommentService {
	return &commentService{commentRepo: commentRepo, postRepo: postRepo}
}
func (s *commentService) CreateComment(userID uint, postID uint, req *request.CreateCommentRequest) (*models.Comment, error) {
	// 检查文章是否存在
	exists, err := s.postRepo.PostExists(postID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrPostNotFound
	}

	comment := &models.Comment{
		Content: req.Content,
		UserID:  userID,
		PostID:  postID,
	}

	return s.commentRepo.CreateComment(comment)
}

// GetCommentsByPostID 获取文章评论列表
func (s *commentService) GetCommentsByPostID(postID uint, page, pageSize int) ([]models.Comment, int64, error) {
	// 先检查文章是否存在
	exists, err := s.postRepo.PostExists(postID)
	if err != nil {
		return nil, 0, err
	}
	if !exists {
		return nil, 0, apperr.ErrPostNotFound
	}

	return s.commentRepo.GetCommentsByPostID(postID, page, pageSize)
}

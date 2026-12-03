package service

import (
	"blog/models"
	"blog/repository"
	"blog/request"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrPostNotFound     = errors.New("文章不存在")
	ErrPermissionDenied = errors.New("无权操作该文章")
)

type PostService struct {
	postRepo *repository.PostRepository
}

func NewPostService(postRepo *repository.PostRepository) *PostService {
	return &PostService{postRepo: postRepo}
}

func (s *PostService) CreatePost(userID uint, req *request.CreatePostRequest) (*models.Post, error) {
	post := &models.Post{
		Title:   req.Title,
		Content: req.Content,
		UserID:  userID,
	}
	if err := s.postRepo.Create(post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s *PostService) QueryPost(id uint) (*models.Post, error) {
	post, err := s.postRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return post, nil
}

func (s *PostService) QueryPosts(page, pageSize int) ([]models.Post, int64, error) {
	return s.postRepo.FindAll(page, pageSize)
}

func (s *PostService) UpdatePost(userID, postID uint, req *request.UpdatePostRequest) error {
	post, err := s.postRepo.FindByID(postID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPostNotFound
		}
		return err
	}

	// 权限校验：只有作者本人能修改
	if post.UserID != userID {
		return ErrPermissionDenied
	}

	// 更新字段
	post.Title = req.Title
	post.Content = req.Content
	return s.postRepo.Update(post)
}

func (s *PostService) DeletePost(userID, postID uint) error {
	post, err := s.postRepo.FindByID(postID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPostNotFound
		}
		return err
	}

	// 权限校验：只有作者本人能删除
	if post.UserID != userID {
		return ErrPermissionDenied
	}

	return s.postRepo.Delete(postID)
}

package repository

import (
	"blog/models"

	"gorm.io/gorm"
)

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// CreateComment 创建评论
func (r *CommentRepository) CreateComment(comment *models.Comment) (*models.Comment, error) {
	err := r.db.Create(comment).Error
	return comment, err
}

// GetCommentsByPostID 分页获取某篇文章的所有评论，按创建时间正序
func (r *CommentRepository) GetCommentsByPostID(postID uint, page, pageSize int) ([]models.Comment, int64, error) {
	var comments []models.Comment
	var total int64

	query := r.db.Model(&models.Comment{}).Where("post_id = ?", postID)

	// 查询总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询，预加载用户信息（仅填充逻辑外键，不产生物理 JOIN）
	offset := (page - 1) * pageSize
	err := query.
		Preload("User").
		Order("created_at ASC").
		Offset(offset).
		Limit(pageSize).
		Find(&comments).Error

	return comments, total, err
}

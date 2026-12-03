package repository

import (
	"blog/models"

	"gorm.io/gorm"
)

type PostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}
func (r *PostRepository) Create(post *models.Post) error {
	return r.db.Create(post).Error
}

func (r *PostRepository) FindByID(id uint) (*models.Post, error) {
	var post models.Post
	// Preload("User") 用于在查询文章时连带查出作者信息
	err := r.db.Preload("User").First(&post, id).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *PostRepository) FindAll(page, pageSize int) ([]models.Post, int64, error) {
	var posts []models.Post
	var total int64

	// 先查总数
	if err := r.db.Model(&models.Post{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询，按创建时间倒序，并预加载作者信息
	offset := (page - 1) * pageSize
	err := r.db.Preload("User").Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&posts).Error
	return posts, total, err
}

func (r *PostRepository) Update(post *models.Post) error {
	// 使用 Select 明确指定要更新的字段，避免零值被忽略或误更新
	return r.db.Model(post).Select("Title", "Content").Updates(post).Error
}

func (r *PostRepository) Delete(id uint) error {
	// GORM 会自动根据 DeletedAt 字段执行软删除 (UPDATE ... SET deleted_at = ...)
	return r.db.Delete(&models.Post{}, id).Error
}

// PostExists 检查文章是否存在（未软删除）
func (r *PostRepository) PostExists(postID uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Post{}).Where("id = ?", postID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

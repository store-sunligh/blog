package models

import (
	"time"

	"gorm.io/gorm"
)

type Comment struct {
	ID        uint           `gorm:"primaryKey;autoIncrement;comment:评论ID" json:"id" example:"1"`
	Content   string         `gorm:"type:text;not null;comment:评论内容" json:"content" example:"写得很好！"`
	UserID    uint           `gorm:"not null;index:idx_comment_user_id;comment:评论者ID" json:"user_id" example:"1"`
	User      User           `gorm:"foreignKey:UserID;references:ID;constraint:false" json:"-"`
	PostID    uint           `gorm:"not null;index:idx_comment_post_id;comment:文章ID" json:"post_id" example:"1"`
	Post      Post           `gorm:"foreignKey:PostID;references:ID;constraint:false" json:"-"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime;comment:创建时间" json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime;comment:更新时间" json:"updated_at" example:"2024-01-01T00:00:00Z"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间;->" json:"-"`
}

func (Comment) TableName() string {
	return "comments"
}

package models

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	ID        uint           `gorm:"primaryKey;autoIncrement;comment:文章ID" json:"id" example:"1"`
	Title     string         `gorm:"size:200;not null;comment:标题" json:"title" example:"GORM 逻辑外键实践"`
	Content   string         `gorm:"type:text;not null;comment:内容" json:"content" example:"文章内容..."`
	UserID    uint           `gorm:"not null;index:idx_post_user_id;comment:作者ID" json:"user_id" example:"1"`
	User      User           `gorm:"foreignKey:UserID;references:ID;constraint:false" json:"-"` // 仅用于 Preload，不建物理外键
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime;comment:创建时间" json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime;comment:更新时间" json:"updated_at" example:"2024-01-01T00:00:00Z"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间;->" json:"-"`
}

func (Post) TableName() string {
	return "posts"
}

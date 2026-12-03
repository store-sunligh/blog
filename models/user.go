package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement;comment:用户ID" json:"id" example:"1"`
	Name      string         `gorm:"size:50;not null;comment:用户名" json:"name" example:"张三"`
	Email     string         `gorm:"size:100;not null;uniqueIndex:idx_user_email;comment:邮箱" json:"email" example:"zhangsan@example.com"`
	Password  string         `gorm:"size:255;not null;comment:密码哈希" json:"-"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime;comment:创建时间" json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime;comment:更新时间" json:"updated_at" example:"2024-01-01T00:00:00Z"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间;->" json:"-"`
}

func (User) TableName() string {
	return "users"
}

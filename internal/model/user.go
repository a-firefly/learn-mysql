package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email" gorm:"size:191;not null;uniqueIndex:uk_users_email"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP"`

	Profile *UserProfile `gorm:"foreignKey:UserID;references:ID"`
	Orders  []Order      `gorm:"foreignKey:UserID;references:ID"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	// MySQL 的默认值用于直接执行 SQL 的插入。GORM 创建用户时也填充返回给调用方的时间。
	if u.CreatedAt.IsZero() {
		u.CreatedAt = tx.NowFunc()
	}
	return nil
}

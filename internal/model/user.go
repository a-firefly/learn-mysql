package model

import "time"

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`

	Profile *UserProfile `gorm:"foreignKey:UserID;references:ID"`
	Order []Order `gorm:"foreignKey:UserID;references:ID"`
}

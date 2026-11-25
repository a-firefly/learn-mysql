package model

type UserProfile struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement"`
	UserID   uint64 `gorm:"not null;uniqueIndex:uk_user_profile_user_id"`
	Nickname string `gorm:"size:100;not null"`
}

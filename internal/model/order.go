package model

import "time"

type Order struct {
	ID         uint64 `gorm:"primaryKey;autoIncrement"`
	OrderNo    string `gorm:"size:64;not null;uniqueIndex"`
	UserID     uint64 `gorm:"not null;index"` // 为啥需要用户 ID？
	TotalCents int64  `gorm:"not null"`
	Status     uint8  `gorm:"not null;default:1"`
	CreatedAt  time.Time

	// 订单属于某个用户
	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:RESTRICT;"`

	// 订单包含多个明细
	Items []OrderItem `gorm:"foreignKey:OrderID;references:ID;constraint:OnDelete:RESTRICT;"`
}

type OrderItem struct {
	ID             uint64  `gorm:"primaryKey;autoIncrement"`
	OrderID        uint64  `gorm:"not null;uniqueIndex:uk_order_product,priority:1"`
	ProductID      uint64  `gorm:"not null;uniqueIndex:uk_order_product,priority:2"`
	Quantity       uint64  `gorm:"not null"`
	UnitPriceCents int64   `gorm:"not null"`
	Product        Product `gorm:"foreignKey:ProductID;references:ID;constraint:OnDelete:RESTRICT;"`
}

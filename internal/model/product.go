package model

import "time"

// ?
// tag 内容错误 有办法检查到吗
type Product struct {
	ID         uint64    `gorm:"primaryKey;autoIncreament"`
	SKU        string    `gorm:"size:64;not null;uniqueIndex:uk_products_sku"`
	Name       string    `gorm:"size:120;not null"`
	CategoryID uint64    `gorm:"not null;index:idx_product_category_status_created,priority:1"`
	Status     uint8     `gorm:"not null;default:1;index:idx_product_category_status_created,priority:2"`
	PriceCents uint64    `gorm:"not null"`
	Stock      uint64    `gorm:"not null;default:0"` // 库存
	CreatedAt  time.Time `gorm:"not null;index:idx_product_category_status_created,priority:3,sort:desc"`
	UpdatedAt  time.Time
	Tags []Tag `gorm:"many2many:product_tags"` // db.AutoMigrate时会创建中间表 product_tags 来实现 product 和 tag 的多对多关系
}

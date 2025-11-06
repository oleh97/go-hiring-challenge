package db

import (
	"github.com/shopspring/decimal"
)

type ProductModel struct {
	ID         uint            `gorm:"primaryKey"`
	Code       string          `gorm:"uniqueIndex;not null"`
	Price      decimal.Decimal `gorm:"type:decimal(10,2);not null"`
	CategoryID *uint           `gorm:"index"`
	Category   CategoryModel   `gorm:"foreignKey:CategoryID;references:ID"`
	Variants   []VariantModel  `gorm:"foreignKey:ProductID;references:ID"`
}

func (ProductModel) TableName() string { return "products" }

type CategoryModel struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func (CategoryModel) TableName() string { return "categories" }

type VariantModel struct {
	ID        uint             `gorm:"primaryKey"`
	ProductID uint             `gorm:"index;not null"`
	Name      string           `gorm:"not null"`
	SKU       string           `gorm:"uniqueIndex;not null"`
	Price     *decimal.Decimal `gorm:"type:decimal(10,2);null"`
}

func (VariantModel) TableName() string { return "product_variants" }

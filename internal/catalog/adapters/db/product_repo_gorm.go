package db

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	"gorm.io/gorm"
)

type GormProductRepository struct {
	db *gorm.DB
}

func NewGormProductRepository(db *gorm.DB) *GormProductRepository {
	return &GormProductRepository{db: db}
}

func (r *GormProductRepository) List(ctx context.Context, f domain.ProductFilter, p domain.Pagination) ([]domain.Product, int64, error) {
	db := currentDB(ctx, r.db).Model(&ProductModel{})

	if f.CategoryCode != "" {
		db = db.Joins("JOIN categories ON categories.id = products.category_id AND categories.code = ?", f.CategoryCode)
	}
	if f.PriceLT != nil {
		val := decimalFromMoney(*f.PriceLT)
		db = db.Where("products.price < ?", val)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []ProductModel
	q := db.Preload("Category").Order("products.id ASC").Offset(p.Offset).Limit(p.Limit)
	if err := q.Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	out := make([]domain.Product, len(rows))
	for i, m := range rows {
		out[i] = toDomainProduct(m, false)
	}
	return out, total, nil
}

func (r *GormProductRepository) GetByCode(ctx context.Context, code string) (domain.Product, error) {
	var row ProductModel
	err := currentDB(ctx, r.db).
		Preload("Category").
		Preload("Variants").
		Where("products.code = ?", code).
		First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return domain.Product{}, domain.ErrProductNotFound
		}
		return domain.Product{}, err
	}
	return toDomainProduct(row, true), nil
}

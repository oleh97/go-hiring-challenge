package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	"gorm.io/gorm"
)

type GormCategoryRepository struct{ db *gorm.DB }

func NewGormCategoryRepository(db *gorm.DB) *GormCategoryRepository {
	return &GormCategoryRepository{db: db}
}

func (r *GormCategoryRepository) ListAll(ctx context.Context) ([]domain.Category, error) {
	db := currentDB(ctx, r.db)
	var rows []CategoryModel
	if err := db.Order("name ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Category, len(rows))
	for i := range rows {
		out[i] = toDomainCategory(rows[i])
	}
	return out, nil
}

func (r *GormCategoryRepository) GetByCode(ctx context.Context, code string) (domain.Category, error) {
	db := currentDB(ctx, r.db)
	var row CategoryModel
	if err := db.Where("code = ?", code).First(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return domain.Category{}, domain.ErrCategoryNotFound
		}
		return domain.Category{}, err
	}
	return toDomainCategory(row), nil
}

func (r *GormCategoryRepository) Create(ctx context.Context, c domain.Category) (domain.Category, error) {
	db := currentDB(ctx, r.db)
	m := CategoryModel{Code: c.Code, Name: c.Name}
	if err := db.Create(&m).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Category{}, domain.ErrDuplicateCategory
		}
		return domain.Category{}, err
	}
	return toDomainCategory(m), nil
}

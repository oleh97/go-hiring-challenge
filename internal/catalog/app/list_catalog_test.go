package app

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	dmocks "github.com/mytheresa/go-hiring-challenge/internal/catalog/domain/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestListCatalog_DefaultsAndMapping(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockProductRepository(ctrl)
	// Expect normalized pagination: offset -> 0, limit -> 10; empty filter
	repo.
		EXPECT().
		List(gomock.Any(), domain.ProductFilter{}, domain.Pagination{Offset: 0, Limit: 10}).
		Return([]domain.Product{
			{Code: "P1", Price: domain.NewMoney(1099, "EUR"), Category: domain.Category{Code: "CLOTHING", Name: "Clothing"}},
			{Code: "P2", Price: domain.NewMoney(999, "EUR"), Category: domain.Category{Code: "SHOES", Name: "Shoes"}},
		}, int64(2), nil)

	uc := NewListCatalogUseCase(repo)
	res, err := uc.Execute(context.Background(), ListCatalogRequest{Offset: -5, Limit: 0})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), res.Total)
	if assert.Len(t, res.Products, 2) {
		assert.Equal(t, "P1", res.Products[0].Code)
		assert.Equal(t, int64(1099), res.Products[0].Price.AmountMinor())
		assert.Equal(t, "CLOTHING", res.Products[0].Category.Code)
	}
}

func TestListCatalog_FiltersAndBounds(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockProductRepository(ctrl)

	// Capture args and assert they match expected filter + pagination after normalization
	repo.
		EXPECT().
		List(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, f domain.ProductFilter, p domain.Pagination) ([]domain.Product, int64, error) {
			assert.Equal(t, "CLOTHING", f.CategoryCode)
			if assert.NotNil(t, f.PriceLT) {
				assert.Equal(t, int64(999), f.PriceLT.AmountMinor())
				assert.Equal(t, "EUR", f.PriceLT.Currency())
			}
			assert.Equal(t, 3, p.Offset)
			assert.Equal(t, 100, p.Limit) // input 200 -> clamp to 100
			return []domain.Product{}, int64(12), nil
		})

	uc := NewListCatalogUseCase(repo)
	price := decimal.NewFromFloat(9.99)
	res, err := uc.Execute(context.Background(), ListCatalogRequest{Offset: 3, Limit: 200, CategoryCode: "CLOTHING", PriceLT: &price})
	assert.NoError(t, err)
	assert.Equal(t, int64(12), res.Total)
}

package app

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	dmocks "github.com/mytheresa/go-hiring-challenge/internal/catalog/domain/mocks"
	"github.com/stretchr/testify/assert"
)

func TestGetProductDetails_Success_Inheritance(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockProductRepository(ctrl)
	// Build a domain product with variants: one explicit priced, one nil (inherit)
	prod := domain.Product{
		Code:     "PROD004",
		Price:    domain.NewMoney(1500, "EUR"),
		Category: domain.Category{Code: "CLOTHING", Name: "Clothing"},
		Variants: []domain.Variant{
			{Code: "SKU004A", Name: "A", Price: ptrMoney(domain.NewMoney(1600, "EUR"))},
			{Code: "SKU004B", Name: "B", Price: nil},
		},
	}
	repo.EXPECT().GetByCode(gomock.Any(), "PROD004").Return(prod, nil)

	uc := NewGetProductDetailsUseCase(repo)
	out, err := uc.Execute(context.Background(), "PROD004")
	assert.NoError(t, err)
	assert.Equal(t, "PROD004", out.Code)
	assert.Equal(t, int64(1500), out.Price.AmountMinor())
	if assert.Len(t, out.Variants, 2) {
		assert.Equal(t, int64(1600), out.Variants[0].Price.AmountMinor())
		assert.Equal(t, int64(1500), out.Variants[1].Price.AmountMinor()) // inherited
	}
}

func TestGetProductDetails_ValidationEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockProductRepository(ctrl)
	// Ensure repo not called
	repo.EXPECT().GetByCode(gomock.Any(), gomock.Any()).Times(0)

	uc := NewGetProductDetailsUseCase(repo)
	_, err := uc.Execute(context.Background(), " ")
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestGetProductDetails_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockProductRepository(ctrl)
	repo.EXPECT().GetByCode(gomock.Any(), "PROD999").Return(domain.Product{}, domain.ErrProductNotFound)

	uc := NewGetProductDetailsUseCase(repo)
	_, err := uc.Execute(context.Background(), "PROD999")
	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}

func ptrMoney(m domain.Money) *domain.Money { return &m }

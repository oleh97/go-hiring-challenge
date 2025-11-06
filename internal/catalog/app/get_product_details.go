package app

import (
	"context"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
)

type VariantDTO struct {
	Code  string       `json:"code"`
	Name  string       `json:"name"`
	Price domain.Money `json:"price"`
}

type ProductDetailDTO struct {
	Code     string       `json:"code"`
	Price    domain.Money `json:"price"`
	Category CategoryDTO  `json:"category"`
	Variants []VariantDTO `json:"variants"`
}

type GetProductDetailsUseCase struct {
	Repo domain.ProductRepository
}

func NewGetProductDetailsUseCase(repo domain.ProductRepository) *GetProductDetailsUseCase {
	return &GetProductDetailsUseCase{Repo: repo}
}

func (uc *GetProductDetailsUseCase) Execute(ctx context.Context, code string) (ProductDetailDTO, error) {
	c := strings.TrimSpace(code)
	if c == "" {
		return ProductDetailDTO{}, domain.ErrValidation
	}

	p, err := uc.Repo.GetByCode(ctx, c)
	if err != nil {
		return ProductDetailDTO{}, err
	}

	out := ProductDetailDTO{
		Code:     p.Code,
		Price:    p.Price,
		Category: CategoryDTO{Code: p.Category.Code, Name: p.Category.Name},
	}
	out.Variants = make([]VariantDTO, len(p.Variants))
	for i, v := range p.Variants {
		price := v.EffectivePrice(p.Price)
		out.Variants[i] = VariantDTO{Code: v.Code, Name: v.Name, Price: price}
	}
	return out, nil
}

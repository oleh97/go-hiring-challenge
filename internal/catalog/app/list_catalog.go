package app

import (
	"context"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	"github.com/shopspring/decimal"
)

type ListCatalogRequest struct {
	Offset       int
	Limit        int
	CategoryCode string
	PriceLT      *decimal.Decimal
}

type CategoryDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ProductDTO struct {
	Code     string       `json:"code"`
	Price    domain.Money `json:"price"`
	Category CategoryDTO  `json:"category"`
}

type ListCatalogResponse struct {
	Products []ProductDTO `json:"products"`
	Total    int64        `json:"total"`
}

type ListCatalogUseCase struct {
	Repo domain.ProductRepository
}

func NewListCatalogUseCase(repo domain.ProductRepository) *ListCatalogUseCase {
	return &ListCatalogUseCase{Repo: repo}
}

func (uc *ListCatalogUseCase) Execute(ctx context.Context, in ListCatalogRequest) (ListCatalogResponse, error) {
	// normalize pagination
	offset := in.Offset
	if offset < 0 {
		offset = 0
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	filter := domain.ProductFilter{}
	if c := strings.TrimSpace(in.CategoryCode); c != "" {
		filter.CategoryCode = c
	}
	if in.PriceLT != nil {
		// convert decimal to Money minor units (cents) in EUR
		cents := in.PriceLT.Mul(decimal.NewFromInt(100)).Round(0).IntPart()
		m := domain.NewMoney(cents, "EUR")
		filter.PriceLT = &m
	}

	prods, total, err := uc.Repo.List(ctx, filter, domain.Pagination{Offset: offset, Limit: limit})
	if err != nil {
		return ListCatalogResponse{}, err
	}

	out := ListCatalogResponse{Total: total}
	out.Products = make([]ProductDTO, len(prods))
	for i, p := range prods {
		out.Products[i] = ProductDTO{
			Code:  p.Code,
			Price: p.Price,
			Category: CategoryDTO{
				Code: p.Category.Code,
				Name: p.Category.Name,
			},
		}
	}
	return out, nil
}

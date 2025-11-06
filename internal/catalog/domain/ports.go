//go:generate mockgen -source=ports.go -destination=./mocks/ports_mock.go -package=mocks
package domain

import (
	"context"
)

type Pagination struct {
	Offset int
	Limit  int
}

type ProductFilter struct {
	CategoryCode string
	PriceLT      *Money
}

type ProductRepository interface {
	List(ctx context.Context, f ProductFilter, p Pagination) (products []Product, total int64, err error)
	GetByCode(ctx context.Context, code string) (Product, error)
}

type CategoryRepository interface {
	ListAll(ctx context.Context) ([]Category, error)
	Create(ctx context.Context, c Category) (Category, error)
	GetByCode(ctx context.Context, code string) (Category, error)
}

type UnitOfWork interface {
	Execute(ctx context.Context, fn func(txCtx context.Context) error) error
}

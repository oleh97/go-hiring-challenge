//go:generate mockgen -source=ports.go -destination=./mocks/usecases_mock.go -package=mocks
package app

import "context"

type ListCatalogExecutor interface {
	Execute(ctx context.Context, in ListCatalogRequest) (ListCatalogResponse, error)
}

type GetProductDetailsExecutor interface {
	Execute(ctx context.Context, code string) (ProductDetailDTO, error)
}

type ListCategoriesExecutor interface {
	Execute(ctx context.Context) (ListCategoriesResponse, error)
}

type CreateCategoryExecutor interface {
	Execute(ctx context.Context, in CreateCategoryRequest) (CategoryDTO, error)
}

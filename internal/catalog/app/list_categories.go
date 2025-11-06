package app

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
)

type ListCategoriesUseCase struct {
	Repo domain.CategoryRepository
}

type ListCategoriesResponse struct {
	Categories []CategoryDTO `json:"categories"`
}

func NewListCategoriesUseCase(repo domain.CategoryRepository) *ListCategoriesUseCase {
	return &ListCategoriesUseCase{Repo: repo}
}

func (uc *ListCategoriesUseCase) Execute(ctx context.Context) (ListCategoriesResponse, error) {
	cats, err := uc.Repo.ListAll(ctx)
	if err != nil {
		return ListCategoriesResponse{}, err
	}
	out := ListCategoriesResponse{Categories: make([]CategoryDTO, len(cats))}
	for i, c := range cats {
		out.Categories[i] = CategoryDTO{Code: c.Code, Name: c.Name}
	}
	return out, nil
}

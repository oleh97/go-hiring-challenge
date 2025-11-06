package app

import (
	"context"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
)

type CreateCategoryRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type CreateCategoryUseCase struct {
	Repo domain.CategoryRepository
	UoW  domain.UnitOfWork
}

func NewCreateCategoryUseCase(repo domain.CategoryRepository, uow domain.UnitOfWork) *CreateCategoryUseCase {
	return &CreateCategoryUseCase{Repo: repo, UoW: uow}
}

func (uc *CreateCategoryUseCase) Execute(ctx context.Context, in CreateCategoryRequest) (CategoryDTO, error) {
	code := strings.TrimSpace(in.Code)
	name := strings.TrimSpace(in.Name)
	if code == "" || name == "" {
		return CategoryDTO{}, domain.ErrValidation
	}
	code = strings.ToUpper(code)

	var out CategoryDTO
	err := uc.UoW.Execute(ctx, func(txCtx context.Context) error {
		c := domain.Category{Code: code, Name: name}
		created, err := uc.Repo.Create(txCtx, c)
		if err != nil {
			return err
		}
		out = CategoryDTO{Code: created.Code, Name: created.Name}
		return nil
	})
	if err != nil {
		return CategoryDTO{}, err
	}
	return out, nil
}

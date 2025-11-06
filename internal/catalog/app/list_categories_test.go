package app

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	dmocks "github.com/mytheresa/go-hiring-challenge/internal/catalog/domain/mocks"
	"github.com/stretchr/testify/assert"
)

func TestListCategoriesUseCase_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockCategoryRepository(ctrl)
	repo.
		EXPECT().
		ListAll(gomock.Any()).
		Return([]domain.Category{{Code: "CLOTHING", Name: "Clothing"}, {Code: "SHOES", Name: "Shoes"}}, nil)

	uc := NewListCategoriesUseCase(repo)
	res, err := uc.Execute(context.Background())
	assert.NoError(t, err)
	assert.Len(t, res.Categories, 2)
	assert.Equal(t, "CLOTHING", res.Categories[0].Code)
}

func TestListCategoriesUseCase_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockCategoryRepository(ctrl)
	repo.
		EXPECT().
		ListAll(gomock.Any()).
		Return(nil, errors.New("db down"))

	uc := NewListCategoriesUseCase(repo)
	_, err := uc.Execute(context.Background())
	assert.Error(t, err)
}

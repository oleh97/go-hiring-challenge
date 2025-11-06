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

func TestCreateCategory_Validation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockCategoryRepository(ctrl)
	uow := dmocks.NewMockUnitOfWork(ctrl)
	// Ensure UoW is not called
	uow.EXPECT().Execute(gomock.Any(), gomock.Any()).Times(0)

	uc := NewCreateCategoryUseCase(repo, uow)
	_, err := uc.Execute(context.Background(), CreateCategoryRequest{Code: " ", Name: ""})
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestCreateCategory_Success_Uppercase(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockCategoryRepository(ctrl)
	uow := dmocks.NewMockUnitOfWork(ctrl)

	// Make Execute run the callback
	uow.EXPECT().Execute(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
	)

	// Capture the argument to verify code uppercasing happens before repo call
	repo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(domain.Category{})).DoAndReturn(
		func(_ context.Context, c domain.Category) (domain.Category, error) {
			assert.Equal(t, "BAGS", c.Code)
			assert.Equal(t, "Bags", c.Name)
			return c, nil
		},
	)

	uc := NewCreateCategoryUseCase(repo, uow)
	res, err := uc.Execute(context.Background(), CreateCategoryRequest{Code: "bags", Name: "Bags"})
	assert.NoError(t, err)
	assert.Equal(t, "BAGS", res.Code)
}

func TestCreateCategory_Duplicate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockCategoryRepository(ctrl)
	uow := dmocks.NewMockUnitOfWork(ctrl)
	uow.EXPECT().Execute(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
	)
	repo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(domain.Category{})).Return(domain.Category{}, domain.ErrDuplicateCategory)

	uc := NewCreateCategoryUseCase(repo, uow)
	_, err := uc.Execute(context.Background(), CreateCategoryRequest{Code: "BAGS", Name: "Bags"})
	assert.ErrorIs(t, err, domain.ErrDuplicateCategory)
}

func TestCreateCategory_UoWFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := dmocks.NewMockCategoryRepository(ctrl)
	uow := dmocks.NewMockUnitOfWork(ctrl)
	// UoW fails before callback
	uow.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(errors.New("tx begin failed"))
	// repo.Create should not be called
	repo.EXPECT().Create(gomock.Any(), gomock.Any()).Times(0)

	uc := NewCreateCategoryUseCase(repo, uow)
	_, err := uc.Execute(context.Background(), CreateCategoryRequest{Code: "BAGS", Name: "Bags"})
	assert.EqualError(t, err, "tx begin failed")
}

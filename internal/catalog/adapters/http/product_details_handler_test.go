package httpadp

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/app"
	appmocks "github.com/mytheresa/go-hiring-challenge/internal/catalog/app/mocks"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	"github.com/stretchr/testify/assert"
)

func TestProductDetailsHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := appmocks.NewMockGetProductDetailsExecutor(ctrl)
	mockUC.
		EXPECT().
		Execute(gomock.Any(), "PROD004").
		Return(app.ProductDetailDTO{Code: "PROD004", Price: domain.NewMoney(1500, "EUR"), Variants: []app.VariantDTO{}}, nil)

	h := NewProductDetailsHandler(mockUC)
	mux := http.NewServeMux()
	mux.Handle("GET /catalog/{code}", h)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD004", nil)
	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var body app.ProductDetailDTO
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "PROD004", body.Code)
	// Ensure price decoded correctly
	assert.Equal(t, int64(1500), body.Price.AmountMinor())
	assert.Equal(t, "EUR", body.Price.Currency())
}

func TestProductDetailsHandler_NotFound_And_Validation_And_Unexpected(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// NotFound
	mockNotFound := appmocks.NewMockGetProductDetailsExecutor(ctrl)
	mockNotFound.
		EXPECT().
		Execute(gomock.Any(), "PROD999").
		Return(app.ProductDetailDTO{}, domain.ErrProductNotFound)
	hNotFound := NewProductDetailsHandler(mockNotFound)
	muxNF := http.NewServeMux()
	muxNF.Handle("GET /catalog/{code}", hNotFound)
	recNF := httptest.NewRecorder()
	reqNF := httptest.NewRequest(http.MethodGet, "/catalog/PROD999", nil)
	muxNF.ServeHTTP(recNF, reqNF)
	assert.Equal(t, http.StatusNotFound, recNF.Code)

	// Validation error mapped to 400
	mockVal := appmocks.NewMockGetProductDetailsExecutor(ctrl)
	mockVal.
		EXPECT().
		Execute(gomock.Any(), "BAD").
		Return(app.ProductDetailDTO{}, domain.ErrValidation)
	hVal := NewProductDetailsHandler(mockVal)
	muxVal := http.NewServeMux()
	muxVal.Handle("GET /catalog/{code}", hVal)
	recVal := httptest.NewRecorder()
	reqVal := httptest.NewRequest(http.MethodGet, "/catalog/BAD", nil)
	muxVal.ServeHTTP(recVal, reqVal)
	assert.Equal(t, http.StatusBadRequest, recVal.Code)

	// Unexpected error -> 500
	mockErr := appmocks.NewMockGetProductDetailsExecutor(ctrl)
	mockErr.
		EXPECT().
		Execute(gomock.Any(), "PROD004").
		Return(app.ProductDetailDTO{}, errors.New("boom"))
	hErr := NewProductDetailsHandler(mockErr)
	muxErr := http.NewServeMux()
	muxErr.Handle("GET /catalog/{code}", hErr)
	recErr := httptest.NewRecorder()
	reqErr := httptest.NewRequest(http.MethodGet, "/catalog/PROD004", nil)
	muxErr.ServeHTTP(recErr, reqErr)
	assert.Equal(t, http.StatusInternalServerError, recErr.Code)
}

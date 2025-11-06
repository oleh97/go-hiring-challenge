package httpadp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/app"
	appmocks "github.com/mytheresa/go-hiring-challenge/internal/catalog/app/mocks"
	"github.com/stretchr/testify/assert"
)

func TestCatalogHandler_Success_Defaults(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := appmocks.NewMockListCatalogExecutor(ctrl)
	mockUC.
		EXPECT().
		Execute(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ any, in app.ListCatalogRequest) (app.ListCatalogResponse, error) {
			assert.Equal(t, 0, in.Offset)
			assert.Equal(t, 10, in.Limit)
			assert.Equal(t, "", in.CategoryCode)
			assert.Nil(t, in.PriceLT)
			return app.ListCatalogResponse{Products: []app.ProductDTO{}, Total: 0}, nil
		})

	h := NewCatalogHandler(mockUC)
	mux := http.NewServeMux()
	mux.Handle("GET /catalog", h)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var body app.ListCatalogResponse
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, int64(0), body.Total)
}

func TestCatalogHandler_ParamsAndNormalization(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := appmocks.NewMockListCatalogExecutor(ctrl)
	mockUC.
		EXPECT().
		Execute(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ any, in app.ListCatalogRequest) (app.ListCatalogResponse, error) {
			assert.Equal(t, 5, in.Offset)
			assert.Equal(t, 1, in.Limit) // limit=0 -> min 1
			assert.Equal(t, "CLOTHING", in.CategoryCode)
			if assert.NotNil(t, in.PriceLT) {
				assert.Equal(t, "9.99", in.PriceLT.String())
			}
			return app.ListCatalogResponse{Products: []app.ProductDTO{}, Total: 12}, nil
		})

	h := NewCatalogHandler(mockUC)
	mux := http.NewServeMux()
	mux.Handle("GET /catalog", h)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/catalog?offset=5&limit=0&category=CLOTHING&price_lt=9.99", nil)
	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var body app.ListCatalogResponse
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, int64(12), body.Total)
}

func TestCatalogHandler_LimitMaxClamp_And_Error500(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// test max clamp and error mapping by failing UC
	mockUC := appmocks.NewMockListCatalogExecutor(ctrl)
	mockUC.
		EXPECT().
		Execute(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ any, in app.ListCatalogRequest) (app.ListCatalogResponse, error) {
			assert.Equal(t, 100, in.Limit) // limit=200 -> clamp to 100
			return app.ListCatalogResponse{}, assert.AnError
		})

	h := NewCatalogHandler(mockUC)
	mux := http.NewServeMux()
	mux.Handle("GET /catalog", h)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/catalog?limit=200", nil)
	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

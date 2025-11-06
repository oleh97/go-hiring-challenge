package httpadp

import (
	"bytes"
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

func TestCategoriesHandlers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// GET /categories success
	listUC := appmocks.NewMockListCategoriesExecutor(ctrl)
	listUC.
		EXPECT().
		Execute(gomock.Any()).
		Return(app.ListCategoriesResponse{Categories: []app.CategoryDTO{{Code: "CLOTHING", Name: "Clothing"}, {Code: "SHOES", Name: "Shoes"}}}, nil)
	getHandler := NewCategoriesListHandler(listUC)
	mux := http.NewServeMux()
	mux.Handle("GET /categories", getHandler)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	mux.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	var getBody struct {
		Categories []app.CategoryDTO `json:"categories"`
	}
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &getBody))
	assert.Len(t, getBody.Categories, 2)

	// POST /categories invalid JSON -> 400 and UC not called
	createUC := appmocks.NewMockCreateCategoryExecutor(ctrl)
	createUC.EXPECT().Execute(gomock.Any(), gomock.Any()).Times(0)
	postHandler := NewCategoriesCreateHandler(createUC)
	mux2 := http.NewServeMux()
	mux2.Handle("POST /categories", postHandler)
	recBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString("{bad json"))
	reqBad.Header.Set("Content-Type", "application/json")
	mux2.ServeHTTP(recBad, reqBad)
	assert.Equal(t, http.StatusBadRequest, recBad.Code)

	// POST /categories success -> 201
	createUC2 := appmocks.NewMockCreateCategoryExecutor(ctrl)
	b, _ := json.Marshal(app.CreateCategoryRequest{Code: "BAGS", Name: "Bags"})
	createUC2.
		EXPECT().
		Execute(gomock.Any(), app.CreateCategoryRequest{Code: "BAGS", Name: "Bags"}).
		Return(app.CategoryDTO{Code: "BAGS", Name: "Bags"}, nil)
	postHandler2 := NewCategoriesCreateHandler(createUC2)
	mux3 := http.NewServeMux()
	mux3.Handle("POST /categories", postHandler2)
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(b))
	req2.Header.Set("Content-Type", "application/json")
	mux3.ServeHTTP(rec2, req2)
	assert.Equal(t, http.StatusCreated, rec2.Code)

	// POST /categories duplicate -> 409
	createUC3 := appmocks.NewMockCreateCategoryExecutor(ctrl)
	createUC3.
		EXPECT().
		Execute(gomock.Any(), gomock.AssignableToTypeOf(app.CreateCategoryRequest{})).
		Return(app.CategoryDTO{}, domain.ErrDuplicateCategory)
	postHandler3 := NewCategoriesCreateHandler(createUC3)
	mux4 := http.NewServeMux()
	mux4.Handle("POST /categories", postHandler3)
	rec3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(b))
	req3.Header.Set("Content-Type", "application/json")
	mux4.ServeHTTP(rec3, req3)
	assert.Equal(t, http.StatusConflict, rec3.Code)

	// POST /categories validation -> 400
	createUC4 := appmocks.NewMockCreateCategoryExecutor(ctrl)
	createUC4.
		EXPECT().
		Execute(gomock.Any(), gomock.AssignableToTypeOf(app.CreateCategoryRequest{})).
		Return(app.CategoryDTO{}, domain.ErrValidation)
	postHandler4 := NewCategoriesCreateHandler(createUC4)
	mux5 := http.NewServeMux()
	mux5.Handle("POST /categories", postHandler4)
	rec4 := httptest.NewRecorder()
	req4 := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(b))
	req4.Header.Set("Content-Type", "application/json")
	mux5.ServeHTTP(rec4, req4)
	assert.Equal(t, http.StatusBadRequest, rec4.Code)

	// POST /categories unexpected -> 500
	createUC5 := appmocks.NewMockCreateCategoryExecutor(ctrl)
	createUC5.
		EXPECT().
		Execute(gomock.Any(), gomock.AssignableToTypeOf(app.CreateCategoryRequest{})).
		Return(app.CategoryDTO{}, errors.New("boom"))
	postHandler5 := NewCategoriesCreateHandler(createUC5)
	mux6 := http.NewServeMux()
	mux6.Handle("POST /categories", postHandler5)
	rec5 := httptest.NewRecorder()
	req5 := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(b))
	req5.Header.Set("Content-Type", "application/json")
	mux6.ServeHTTP(rec5, req5)
	assert.Equal(t, http.StatusInternalServerError, rec5.Code)
}

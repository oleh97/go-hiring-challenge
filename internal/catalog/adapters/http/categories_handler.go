package httpadp

import (
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/app"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	apiresp "github.com/mytheresa/go-hiring-challenge/internal/platform/api"
)

type CategoriesListHandler struct{ UC app.ListCategoriesExecutor }

type CategoriesCreateHandler struct{ UC app.CreateCategoryExecutor }

func NewCategoriesListHandler(uc app.ListCategoriesExecutor) *CategoriesListHandler {
	return &CategoriesListHandler{UC: uc}
}

func NewCategoriesCreateHandler(uc app.CreateCategoryExecutor) *CategoriesCreateHandler {
	return &CategoriesCreateHandler{UC: uc}
}

func (h *CategoriesListHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res, err := h.UC.Execute(r.Context())
	if err != nil {
		apiresp.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	apiresp.OKResponse(w, res)
}

func (h *CategoriesCreateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var in app.CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		apiresp.ErrorResponse(w, http.StatusBadRequest, "invalid json body")
		return
	}
	res, err := h.UC.Execute(r.Context(), in)
	if err != nil {
		switch err {
		case domain.ErrValidation:
			apiresp.ErrorResponse(w, http.StatusBadRequest, err.Error())
			return
		case domain.ErrDuplicateCategory:
			apiresp.ErrorResponse(w, http.StatusConflict, err.Error())
			return
		default:
			apiresp.ErrorResponse(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	apiresp.CreatedResponse(w, res)
}

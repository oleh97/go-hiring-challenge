package httpadp

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/app"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	apiresp "github.com/mytheresa/go-hiring-challenge/internal/platform/api"
)

type ProductDetailsHandler struct {
	UC app.GetProductDetailsExecutor
}

func NewProductDetailsHandler(uc app.GetProductDetailsExecutor) *ProductDetailsHandler {
	return &ProductDetailsHandler{UC: uc}
}

func (h *ProductDetailsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	res, err := h.UC.Execute(r.Context(), code)
	if err != nil {
		switch err {
		case domain.ErrProductNotFound:
			apiresp.ErrorResponse(w, http.StatusNotFound, err.Error())
			return
		case domain.ErrValidation:
			apiresp.ErrorResponse(w, http.StatusBadRequest, err.Error())
			return
		default:
			apiresp.ErrorResponse(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	apiresp.OKResponse(w, res)
}

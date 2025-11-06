package httpadp

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/app"
	apiresp "github.com/mytheresa/go-hiring-challenge/internal/platform/api"
	"github.com/shopspring/decimal"
)

type CatalogHandler struct {
	UC app.ListCatalogExecutor
}

func NewCatalogHandler(uc app.ListCatalogExecutor) *CatalogHandler { return &CatalogHandler{UC: uc} }

func (h *CatalogHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	// parse offset and limit
	offset := parseIntDefault(q.Get("offset"), 0)
	limit := parseIntDefault(q.Get("limit"), 10)
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	category := q.Get("category")

	var pricePtr *decimal.Decimal
	if v := q.Get("price_lt"); v != "" {
		if d, err := decimal.NewFromString(v); err == nil {
			pricePtr = &d
		}
	}

	res, err := h.UC.Execute(r.Context(), app.ListCatalogRequest{
		Offset:       offset,
		Limit:        limit,
		CategoryCode: category,
		PriceLT:      pricePtr,
	})
	if err != nil {
		apiresp.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	apiresp.OKResponse(w, res)
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

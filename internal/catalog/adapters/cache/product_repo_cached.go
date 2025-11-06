package cacheadp

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	platcache "github.com/mytheresa/go-hiring-challenge/internal/platform/cache"
)

type CachedProductRepository struct {
	inner domain.ProductRepository
	c     platcache.Cache
	ttl   time.Duration
}

func NewCachedProductRepository(inner domain.ProductRepository, c platcache.Cache, ttl time.Duration) *CachedProductRepository {
	return &CachedProductRepository{inner: inner, c: c, ttl: ttl}
}

func (r *CachedProductRepository) List(ctx context.Context, f domain.ProductFilter, p domain.Pagination) ([]domain.Product, int64, error) {
	// Cache the list using a stable key derived from filter+pagination
	key := listKey(f, p)
	if b, ok := r.c.Get(ctx, key); ok {
		var payload struct {
			Items []domain.Product `json:"items"`
			Total int64            `json:"total"`
		}
		if err := json.Unmarshal(b, &payload); err == nil {
			return payload.Items, payload.Total, nil
		}
	}
	items, total, err := r.inner.List(ctx, f, p)
	if err != nil {
		return nil, 0, err
	}
	_ = r.storeList(ctx, key, items, total)
	return items, total, nil
}

func (r *CachedProductRepository) GetByCode(ctx context.Context, code string) (domain.Product, error) {
	key := fmt.Sprintf("product:code:%s", code)
	if b, ok := r.c.Get(ctx, key); ok {
		var p domain.Product
		if err := json.Unmarshal(b, &p); err == nil {
			return p, nil
		}
	}
	p, err := r.inner.GetByCode(ctx, code)
	if err != nil {
		return domain.Product{}, err
	}
	if b, err := json.Marshal(p); err == nil {
		r.c.Set(ctx, key, b, r.ttl)
	}
	return p, nil
}

func (r *CachedProductRepository) storeList(ctx context.Context, key string, items []domain.Product, total int64) error {
	payload := struct {
		Items []domain.Product `json:"items"`
		Total int64            `json:"total"`
	}{Items: items, Total: total}
	if b, err := json.Marshal(payload); err == nil {
		r.c.Set(ctx, key, b, r.ttl)
	}
	return nil
}

func listKey(f domain.ProductFilter, p domain.Pagination) string {
	k := struct {
		F domain.ProductFilter `json:"f"`
		P domain.Pagination    `json:"p"`
	}{F: f, P: p}
	b, _ := json.Marshal(k)
	sum := sha1.Sum(b)
	return "product:list:" + hex.EncodeToString(sum[:])
}

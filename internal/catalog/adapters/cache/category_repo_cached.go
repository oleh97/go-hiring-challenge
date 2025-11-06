package cacheadp

import (
	"context"
	"encoding/json"
	"time"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	platcache "github.com/mytheresa/go-hiring-challenge/internal/platform/cache"
)

type CachedCategoryRepository struct {
	inner domain.CategoryRepository
	c     platcache.Cache
	ttl   time.Duration
}

func NewCachedCategoryRepository(inner domain.CategoryRepository, c platcache.Cache, ttl time.Duration) *CachedCategoryRepository {
	return &CachedCategoryRepository{inner: inner, c: c, ttl: ttl}
}

func (r *CachedCategoryRepository) ListAll(ctx context.Context) ([]domain.Category, error) {
	key := "categories:list"
	if b, ok := r.c.Get(ctx, key); ok {
		var out []domain.Category
		if err := json.Unmarshal(b, &out); err == nil {
			return out, nil
		}
	}
	items, err := r.inner.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if b, err := json.Marshal(items); err == nil {
		r.c.Set(ctx, key, b, r.ttl)
	}
	return items, nil
}

func (r *CachedCategoryRepository) GetByCode(ctx context.Context, code string) (domain.Category, error) {
	key := "categories:code:" + code
	if b, ok := r.c.Get(ctx, key); ok {
		var out domain.Category
		if err := json.Unmarshal(b, &out); err == nil {
			return out, nil
		}
	}
	c, err := r.inner.GetByCode(ctx, code)
	if err != nil {
		return domain.Category{}, err
	}
	if b, err := json.Marshal(c); err == nil {
		r.c.Set(ctx, key, b, r.ttl)
	}
	return c, nil
}

func (r *CachedCategoryRepository) Create(ctx context.Context, c domain.Category) (domain.Category, error) {
	// Delegate to inner and then invalidate relevant caches
	created, err := r.inner.Create(ctx, c)
	if err != nil {
		return domain.Category{}, err
	}
	r.c.Delete(ctx, "categories:list")
	r.c.Delete(ctx, "categories:code:"+created.Code)
	return created, nil
}

package db

import (
	"context"

	"gorm.io/gorm"
)

type txKey struct{}

func dbFromCtx(ctx context.Context) (*gorm.DB, bool) {
	v := ctx.Value(txKey{})
	if v == nil {
		return nil, false
	}
	db, ok := v.(*gorm.DB)
	return db, ok
}

func currentDB(ctx context.Context, root *gorm.DB) *gorm.DB {
	if tx, ok := dbFromCtx(ctx); ok && tx != nil {
		return tx.WithContext(ctx)
	}
	return root.WithContext(ctx)
}

type GormUnitOfWork struct{ db *gorm.DB }

func NewGormUnitOfWork(db *gorm.DB) *GormUnitOfWork { return &GormUnitOfWork{db: db} }

func (u *GormUnitOfWork) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	return u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txKey{}, tx)
		return fn(txCtx)
	})
}

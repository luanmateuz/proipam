package gorm

import (
	"context"

	"gorm.io/gorm"

	"github.com/luanmateuz/proipam/internal/ports"
)

type txKey struct{}

type transactor struct {
	db *gorm.DB
}

func NewTransactor(db *gorm.DB) ports.Transactor {
	return &transactor{db: db}
}

// WithinTx runs fn in a transaction. Inside an outer WithinTx, fn joins the outer transaction,
// so the whole unit is committed or rolled back together.
func (t *transactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, inside := ctx.Value(txKey{}).(*gorm.DB); inside {
		return fn(ctx)
	}

	return t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// conn returns the transaction of ctx when there is one, otherwise db.
// Every repository that takes part in a transaction queries through it.
func conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, inside := ctx.Value(txKey{}).(*gorm.DB); inside {
		return tx.WithContext(ctx)
	}

	return db.WithContext(ctx)
}

package contexts

import (
	"context"

	"github.com/uptrace/bun"
)

type dbKey struct{}

func ContextWithDB(ctx context.Context, db *bun.DB) context.Context {
	return context.WithValue(ctx, dbKey{}, db)
}

func DBFromContext(ctx context.Context) *bun.DB {
	return ctx.Value(dbKey{}).(*bun.DB)
}

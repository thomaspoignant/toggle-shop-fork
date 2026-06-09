package db

import (
	"context"
	"fmt"
)

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Image       string  `json:"image"`
	Description string  `json:"description"`
}

type Database interface {
	Get(ctx context.Context, table string, id int) (*Product, error)
	List(ctx context.Context, table string) ([]*Product, error)
}

var (
	sqliteInstance = newSqliteDb()
)

func GetConnection(ctx context.Context, targetingKey string) (Database, error) {
	return sqliteInstance, nil
}

func tableData(data map[string]map[int]*Product, table string) (map[int]*Product, error) {
	t, ok := data[table]
	if !ok {
		return nil, fmt.Errorf("table %q not found", table)
	}
	return t, nil
}

func targetingKeyFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(targetingKeyCtxKey{}).(string); ok {
		return v
	}
	return ""
}

type targetingKeyCtxKey struct{}

func WithTargetingKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, targetingKeyCtxKey{}, key)
}

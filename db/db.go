package db

import (
	"context"

	"mymodule/model"
)

// DB is the interface for database operations.
type DB interface {
	CreateTable(ctx context.Context, table *model.Table) error
	GetTable(ctx context.Context, tableName string) (*model.Table, error)
}

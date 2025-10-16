package db

import (
	"context"
	"log"

	"mymodule/model"
)

// MockDB is a mock implementation of the DB interface.
// It allows us to test the application's business logic without a real database.
type MockDB struct{}

// NewMockDB creates a new MockDB instance.
func NewMockDB() *MockDB {
	return &MockDB{}
}

// CreateTable is a mock implementation of the CreateTable method.
func (m *MockDB) CreateTable(ctx context.Context, table *model.Table) error {
	// In a real implementation, this would create a table in the database.
	// For the mock, we can simply log the table name.
	log.Printf("MockDB: Creating table '%s'", table.Name)
	return nil
}

// GetTable is a mock implementation of the GetTable method.
func (m *MockDB) GetTable(ctx context.Context, tableName string) (*model.Table, error) {
	// In a real implementation, this would retrieve table metadata from the database.
	// For the mock, we can return a dummy table.
	log.Printf("MockDB: Getting table '%s'", tableName)
	return &model.Table{
		Name: tableName,
		Columns: []model.Column{
			{Name: "id", Type: "INTEGER"},
			{Name: "name", Type: "TEXT"},
		},
	}, nil
}

// ... (other mock methods can be added here)

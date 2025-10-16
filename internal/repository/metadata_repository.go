package repository

import (
	"database/sql"

	"mymodule/internal/models"
)

// MetadataRepository is a repository for accessing metadata from the database.
type MetadataRepository struct {
	db *sql.DB
}

// NewMetadataRepository creates a new MetadataRepository.
func NewMetadataRepository(db *sql.DB) *MetadataRepository {
	return &MetadataRepository{db: db}
}

// GetTableAttribute retrieves the metadata for a specific table by its logical name.
func (r *MetadataRepository) GetTableAttribute(tableName string) (*models.TableAttribute, error) {
	row := r.db.QueryRow("SELECT tableName, dbtable, sort, functions, groupby, tableKey, pageTitle, joinStr, definColumns FROM table_attribute WHERE tableName = ?", tableName)

	attr := &models.TableAttribute{}
	err := row.Scan(&attr.TableName, &attr.Dbtable, &attr.Sort, &attr.Functions, &attr.Groupby, &attr.TableKey, &attr.PageTitle, &attr.JoinStr, &attr.DefinColumns)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Or a custom not-found error
		}
		return nil, err
	}
	return attr, nil
}

// GetColumnAttributes retrieves all column attributes for a given physical table name.
func (r *MetadataRepository) GetColumnAttributes(dbTableName string) ([]*models.ColumnAttribute, error) {
	rows, err := r.db.Query("SELECT id, dbTableName, name, pagename, IsShowInList, searchFlag, editFlag, showType, queryType, IsRequired FROM column_attribute WHERE dbTableName = ?", dbTableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []*models.ColumnAttribute
	for rows.Next() {
		col := &models.ColumnAttribute{}
		if err := rows.Scan(&col.ID, &col.DbTableName, &col.Name, &col.Pagename, &col.IsShowInList, &col.SearchFlag, &col.EditFlag, &col.ShowType, &col.QueryType, &col.IsRequired); err != nil {
			return nil, err
		}
		columns = append(columns, col)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return columns, nil
}

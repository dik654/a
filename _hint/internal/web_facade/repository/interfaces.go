package repository

import (
	"database/sql"
)

// WebFacadeRepository defines the interface for web facade database operations
type WebFacadeRepository interface {
	// Basic repository interface - can be extended as needed
	GetDB() *sql.DB
}

// webFacadeRepository implements the WebFacadeRepository interface
type webFacadeRepository struct {
	db *sql.DB
}

// NewWebFacadeRepository creates a new web facade repository instance
func NewWebFacadeRepository(db *sql.DB) WebFacadeRepository {
	return &webFacadeRepository{
		db: db,
	}
}

// GetDB returns the database connection
func (r *webFacadeRepository) GetDB() *sql.DB {
	return r.db
}

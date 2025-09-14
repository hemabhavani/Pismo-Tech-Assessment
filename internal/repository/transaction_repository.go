package repository

import (
	"database/sql"
	"fmt"
	"time"

	"Pismo-Tech-Assessment/internal/models"
)

// transactionRepository implements TransactionRepository interface
type transactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *sql.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

// Create creates a new transaction
func (r *transactionRepository) Create(transaction *models.Transaction) error {
	query := `
		INSERT INTO transactions (account_id, operation_type_id, amount, event_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING transaction_id`

	now := time.Now()
	transaction.EventDate = now
	transaction.CreatedAt = now
	transaction.UpdatedAt = now

	err := r.db.QueryRow(query,
		transaction.AccountID,
		transaction.OperationTypeID,
		transaction.Amount,
		transaction.EventDate,
		transaction.CreatedAt,
		transaction.UpdatedAt,
	).Scan(&transaction.TransactionID)

	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

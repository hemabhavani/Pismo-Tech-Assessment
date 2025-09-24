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

func (r *transactionRepository) BeginTx() (*sql.Tx, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to Begin DB Transaction: %w", err)
	}

	return tx, nil
}

// Create creates a new transaction
func (r *transactionRepository) Create(tx *sql.Tx, transaction *models.Transaction) error {
	query := `
		INSERT INTO transactions (account_id, operation_type_id, amount,balance, event_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6,$7)
		RETURNING transaction_id`

	now := time.Now()
	transaction.EventDate = now
	transaction.CreatedAt = now
	transaction.UpdatedAt = now

	err := tx.QueryRow(query,
		transaction.AccountID,
		transaction.OperationTypeID,
		transaction.Amount,
		transaction.Balance,
		transaction.EventDate,
		transaction.CreatedAt,
		transaction.UpdatedAt,
	).Scan(&transaction.TransactionID)

	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// GetByAccountID retrieves all transactions for an account
func (r *transactionRepository) GetByAccountID(accountID int) ([]*models.Transaction, error) {
	query := `
		SELECT transaction_id, account_id, operation_type_id, amount, balance,event_date, created_at, updated_at
		FROM transactions
		WHERE account_id = $1
		ORDER BY event_date DESC`

	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*models.Transaction
	for rows.Next() {
		transaction := &models.Transaction{}
		err := rows.Scan(
			&transaction.TransactionID,
			&transaction.AccountID,
			&transaction.OperationTypeID,
			&transaction.Amount,
			&transaction.Balance,
			&transaction.EventDate,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate transactions: %w", err)
	}

	return transactions, nil
}

func (r *transactionRepository) GetDebitTranscations(tx *sql.Tx, accountID int) ([]*models.Transaction, error) {
	query := `
		SELECT transaction_id, account_id, operation_type_id, amount,balance, event_date, created_at, updated_at
		FROM transactions
		WHERE account_id = $1 AND balance <0
		ORDER BY event_date ASC`

	rows, err := tx.Query(query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*models.Transaction
	for rows.Next() {
		transaction := &models.Transaction{}
		err := rows.Scan(
			&transaction.TransactionID,
			&transaction.AccountID,
			&transaction.OperationTypeID,
			&transaction.Amount,
			&transaction.Balance,
			&transaction.EventDate,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate transactions: %w", err)
	}

	return transactions, nil
}

func (r *transactionRepository) UpdateTransactionBalance(tx *sql.Tx, transactionID int, balance float64) error {

	query := `
	UPDATE transactions
	SET balance = $1, updated_at= $2
	WHERE transaction_id = $3
	`
	_, err := tx.Exec(query, balance, time.Now(), transactionID)

	if err != nil {
		return fmt.Errorf("failed to update balance in transaction: %w", err)
	}

	return nil
}

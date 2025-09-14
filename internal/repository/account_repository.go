package repository

import (
	"database/sql"
	"fmt"
	"time"

	"Pismo-Tech-Assessment/internal/models"
)

// accountRepository implements AccountRepository interface
type accountRepository struct {
	db *sql.DB
}

// NewAccountRepository creates a new account repository
func NewAccountRepository(db *sql.DB) AccountRepository {
	return &accountRepository{db: db}
}

// Create creates a new account
func (r *accountRepository) Create(account *models.Account) error {
	query := `
		INSERT INTO accounts (document_number, created_at, updated_at)
		VALUES ($1, $2, $3)
		RETURNING account_id`
	
	now := time.Now()
	account.CreatedAt = now
	account.UpdatedAt = now
	
	err := r.db.QueryRow(query, account.DocumentNumber, account.CreatedAt, account.UpdatedAt).
		Scan(&account.AccountID)
	
	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}
	
	return nil
}

// GetByID retrieves an account by ID
func (r *accountRepository) GetByID(id int) (*models.Account, error) {
	query := `
		SELECT account_id, document_number, created_at, updated_at
		FROM accounts
		WHERE account_id = $1`
	
	account := &models.Account{}
	err := r.db.QueryRow(query, id).Scan(
		&account.AccountID,
		&account.DocumentNumber,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	
	return account, nil
}

// GetByDocumentNumber retrieves an account by document number
func (r *accountRepository) GetByDocumentNumber(documentNumber string) (*models.Account, error) {
	query := `
		SELECT account_id, document_number, created_at, updated_at
		FROM accounts
		WHERE document_number = $1`
	
	account := &models.Account{}
	err := r.db.QueryRow(query, documentNumber).Scan(
		&account.AccountID,
		&account.DocumentNumber,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	
	return account, nil
} 
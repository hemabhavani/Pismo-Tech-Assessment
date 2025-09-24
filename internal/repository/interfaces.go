package repository

import (
	"Pismo-Tech-Assessment/internal/models"
	"database/sql"
)

// AccountRepository interface for account operations
type AccountRepository interface {
	Create(account *models.Account) error
	GetByID(id int) (*models.Account, error)
	GetByDocumentNumber(documentNumber string) (*models.Account, error)
}

// TransactionRepository interface for transaction operations
type TransactionRepository interface {
	Create(tx *sql.Tx, transaction *models.Transaction) error
	GetByAccountID(accountID int) ([]*models.Transaction, error)
	GetDebitTranscations(tx *sql.Tx, accountID int) ([]*models.Transaction, error)
	UpdateTransactionBalance(tx *sql.Tx, transactionID int, balance float64) error
	BeginTx() (*sql.Tx, error)
}

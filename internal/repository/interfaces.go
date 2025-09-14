package repository

import "Pismo-Tech-Assessment/internal/models"

// AccountRepository interface for account operations
type AccountRepository interface {
	Create(account *models.Account) error
	GetByID(id int) (*models.Account, error)
	GetByDocumentNumber(documentNumber string) (*models.Account, error)
}

// TransactionRepository interface for transaction operations
type TransactionRepository interface {
	Create(transaction *models.Transaction) error
}

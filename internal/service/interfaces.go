package service

import "Pismo-Tech-Assessment/internal/models"

// AccountService interface for account business logic
type AccountService interface {
	CreateAccount(request *models.CreateAccountRequest) (*models.AccountResponse, error)
	GetAccount(accountID int) (*models.AccountResponse, error)
}

// TransactionService interface for transaction business logic
type TransactionService interface {
	CreateTransaction(request *models.CreateTransactionRequest) (*models.TransactionResponse, error)
	GetTransactionsByAccount(accountID int) ([]*models.Transaction, error)
}

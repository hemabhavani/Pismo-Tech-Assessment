package service

import (
	"fmt"

	"Pismo-Tech-Assessment/internal/models"
	"Pismo-Tech-Assessment/internal/repository"
)

// transactionService implements TransactionService interface
type transactionService struct {
	transactionRepo repository.TransactionRepository
	accountRepo     repository.AccountRepository
}

// NewTransactionService creates a new transaction service
func NewTransactionService(
	transactionRepo repository.TransactionRepository,
	accountRepo repository.AccountRepository,
) TransactionService {
	return &transactionService{
		transactionRepo: transactionRepo,
		accountRepo:     accountRepo,
	}
}

// CreateTransaction creates a new transaction with validation and amount processing
func (s *transactionService) CreateTransaction(request *models.CreateTransactionRequest) (*models.TransactionResponse, error) {
	// Validate request
	if err := s.validateCreateTransactionRequest(request); err != nil {
		return nil, err
	}

	// Validate account exists
	account, err := s.accountRepo.GetByID(request.AccountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}

	// Process amount based on operation type
	processedAmount := ProcessAmount(request.OperationTypeID, request.Amount)

	// Create transaction entity
	transaction := &models.Transaction{
		AccountID:       account.AccountID,
		OperationTypeID: request.OperationTypeID,
		Amount:          processedAmount,
	}

	// Save to database
	if err := s.transactionRepo.Create(transaction); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Return response
	return &models.TransactionResponse{
		TransactionID:   transaction.TransactionID,
		AccountID:       transaction.AccountID,
		OperationTypeID: transaction.OperationTypeID,
		Amount:          transaction.Amount,
		EventDate:       transaction.EventDate,
	}, nil
}

// ProcessAmount processes the amount based on operation type
// Debit operations (purchase, installment purchase, withdrawal) are stored as negative
// Credit operations (payment) are stored as positive
func ProcessAmount(operationType int, amount float64) float64 {
	if models.IsDebitOperation(operationType) {
		return -amount
	}
	return amount
}

// validateCreateTransactionRequest validates the create transaction request
func (s *transactionService) validateCreateTransactionRequest(request *models.CreateTransactionRequest) error {
	if request == nil {
		return fmt.Errorf("request cannot be nil")
	}

	if request.AccountID <= 0 {
		return fmt.Errorf("account ID must be positive")
	}

	if request.OperationTypeID <= 0 {
		return fmt.Errorf("operation type ID must be positive")
	}

	if request.Amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}

	return nil
}

package service

import (
	"fmt"
	"log"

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
		Balance:         processedAmount,
	}
	dbtx, err := s.transactionRepo.BeginTx()
	if err != nil {
		return nil, err
	}

	defer func() {
		if dbtx == nil {
			return
		}
		if err != nil {
			dbtx.Rollback()
		} else {
			dbtx.Commit()
		}
	}()

	if !models.IsDebitOperation(request.OperationTypeID) {

		creditAmount := request.Amount
		//discharge
		unpaidTxs, err := s.transactionRepo.GetDebitTranscations(dbtx, request.AccountID)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch debit transactions: %w", err)
		}

		for _, tx := range unpaidTxs {

			if creditAmount <= 0 {
				break
			}

			debitAmount := tx.Balance * (-1)
			if creditAmount > debitAmount {
				tx.Balance = 0
				creditAmount = creditAmount - debitAmount
			} else {
				tx.Balance = tx.Balance + creditAmount
				creditAmount = 0
			}
			// update the tx in db
			log.Print("calling UpdateTransactionBalance ")
			err = s.transactionRepo.UpdateTransactionBalance(dbtx, tx.TransactionID, tx.Balance)
			if err != nil {
				return nil, fmt.Errorf("failed to update balance in transactions: %w", err)
			}
		}
		transaction.Balance = creditAmount
	}
	// Save to database
	if err := s.transactionRepo.Create(dbtx, transaction); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Return response
	return &models.TransactionResponse{
		TransactionID:   transaction.TransactionID,
		AccountID:       transaction.AccountID,
		OperationTypeID: transaction.OperationTypeID,
		Amount:          transaction.Amount,
		Balance:         transaction.Balance,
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

// GetTransactionsByAccount retrieves all transactions for an account
func (s *transactionService) GetTransactionsByAccount(accountID int) ([]*models.Transaction, error) {
	// Validate account ID
	if accountID <= 0 {
		return nil, fmt.Errorf("invalid account ID")
	}

	// Validate account exists
	_, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}

	// Get transactions from repository
	transactions, err := s.transactionRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	return transactions, nil
}

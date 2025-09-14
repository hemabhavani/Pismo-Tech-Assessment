package service

import (
	"fmt"
	"strings"

	"Pismo-Tech-Assessment/internal/models"
	"Pismo-Tech-Assessment/internal/repository"
)

// accountService implements AccountService interface
type accountService struct {
	accountRepo repository.AccountRepository
}

// NewAccountService creates a new account service
func NewAccountService(accountRepo repository.AccountRepository) AccountService {
	return &accountService{
		accountRepo: accountRepo,
	}
}

// CreateAccount creates a new account with validation
func (s *accountService) CreateAccount(request *models.CreateAccountRequest) (*models.AccountResponse, error) {
	// Validate request
	if err := s.validateCreateAccountRequest(request); err != nil {
		return nil, err
	}

	// Check if account with same document number already exists
	existing, _ := s.accountRepo.GetByDocumentNumber(request.DocumentNumber)
	if existing != nil {
		return nil, fmt.Errorf("account with document number %s already exists", request.DocumentNumber)
	}

	// Create account entity
	account := &models.Account{
		DocumentNumber: request.DocumentNumber,
	}

	// Save to database
	if err := s.accountRepo.Create(account); err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	// Return response
	return &models.AccountResponse{
		AccountID:      account.AccountID,
		DocumentNumber: account.DocumentNumber,
	}, nil
}

// GetAccount retrieves an account by ID
func (s *accountService) GetAccount(accountID int) (*models.AccountResponse, error) {
	// Validate account ID
	if accountID <= 0 {
		return nil, fmt.Errorf("invalid account ID")
	}

	// Get account from repository
	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	// Return response
	return &models.AccountResponse{
		AccountID:      account.AccountID,
		DocumentNumber: account.DocumentNumber,
	}, nil
}

// validateCreateAccountRequest validates the create account request
func (s *accountService) validateCreateAccountRequest(request *models.CreateAccountRequest) error {
	if request == nil {
		return fmt.Errorf("request cannot be nil")
	}

	if strings.TrimSpace(request.DocumentNumber) == "" {
		return fmt.Errorf("document number is required")
	}

	// Basic document number validation (you can add more specific validation as needed)
	if len(request.DocumentNumber) < 3 || len(request.DocumentNumber) > 20 {
		return fmt.Errorf("document number must be between 3 and 20 characters")
	}

	return nil
} 
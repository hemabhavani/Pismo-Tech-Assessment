package tests

import (
	"database/sql"
	"fmt"
	"testing"

	"Pismo-Tech-Assessment/internal/models"
	"Pismo-Tech-Assessment/internal/service"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTransactionRepository is a mock implementation of TransactionRepository
type MockTransactionRepository struct {
	mock.Mock
}

func (m *MockTransactionRepository) Create(tx *sql.Tx, transaction *models.Transaction) error {
	args := m.Called(tx, transaction)
	return args.Error(0)
}

func (m *MockTransactionRepository) GetByAccountID(accountID int) ([]*models.Transaction, error) {
	args := m.Called(accountID)
	return nil, args.Error(1)
}

func (m *MockTransactionRepository) GetDebitTranscations(tx *sql.Tx, accountID int) ([]*models.Transaction, error) {
	args := m.Called(tx, accountID)
	if v := args.Get(0); v != nil {
		return v.([]*models.Transaction), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockTransactionRepository) UpdateTransactionBalance(tx *sql.Tx, transactionID int, balance float64) error {
	args := m.Called(tx, transactionID, balance)
	return args.Error(0)
}

func (m *MockTransactionRepository) BeginTx() (*sql.Tx, error) {
	args := m.Called()
	if tx := args.Get(0); tx != nil {
		return tx.(*sql.Tx), args.Error(1)
	}
	return nil, args.Error(1)
}
func TestTransactionService_CreateTransaction(t *testing.T) {
	tests := []struct {
		name           string
		request        *models.CreateTransactionRequest
		setupMocks     func(*MockTransactionRepository, *MockAccountRepository, *sql.DB)
		expectedErr    bool
		expectedAmount float64
	}{
		{
			name: "successful purchase transaction (negative amount)",
			request: &models.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: models.Purchase,
				Amount:          50.0,
			},
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository, db *sql.DB) {
				account := &models.Account{AccountID: 1, DocumentNumber: "12345678900"}

				ar.On("GetByID", 1).Return(account, nil)
				tx, _ := db.Begin()
				tr.On("BeginTx").Return(tx, nil)
				tr.On("Create", tx, mock.AnythingOfType("*models.Transaction")).Return(nil).Run(func(args mock.Arguments) {
					transaction := args.Get(1).(*models.Transaction)
					transaction.TransactionID = 1
				})
			},
			expectedErr:    false,
			expectedAmount: -50.0,
		},
		{
			name: "successful payment transaction (positive amount)",
			request: &models.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: models.Payment,
				Amount:          100.0,
			},
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository, db *sql.DB) {
				account := &models.Account{AccountID: 1, DocumentNumber: "12345678900"}

				ar.On("GetByID", 1).Return(account, nil)
				tx, _ := db.Begin()
				tr.On("BeginTx").Return(tx, nil)
				tr.On("GetDebitTranscations", tx, 1).Return([]*models.Transaction{}, nil)

				tr.On("Create", tx, mock.AnythingOfType("*models.Transaction")).Return(nil).Run(func(args mock.Arguments) {
					transaction := args.Get(1).(*models.Transaction)
					transaction.TransactionID = 1
				})
			},
			expectedErr:    false,
			expectedAmount: 100.0,
		},
		{
			name: "successful payment transaction with discharge",
			request: &models.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: models.Payment,
				Amount:          100.0,
			},
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository, db *sql.DB) {
				account := &models.Account{AccountID: 1, DocumentNumber: "12345678900"}

				// Account exists
				ar.On("GetByID", 1).Return(account, nil)

				// Unpaid debit transactions
				unpaidTxs := []*models.Transaction{
					{TransactionID: 2, Amount: -60.0, Balance: -60.0},
					{TransactionID: 3, Amount: -60.0, Balance: -60.0},
				}

				tx, _ := db.Begin()
				tr.On("BeginTx").Return(tx, nil)
				tr.On("GetDebitTranscations", tx, 1).Return(unpaidTxs, nil)
				tr.On("UpdateTransactionBalance", tx, 2, 0.0).Return(nil)
				tr.On("UpdateTransactionBalance", tx, 3, -20.0).Return(nil)
				tr.On("Create", tx, mock.AnythingOfType("*models.Transaction")).Return(nil).Run(func(args mock.Arguments) {
					transaction := args.Get(1).(*models.Transaction)
					transaction.TransactionID = 1
				})
			},
			expectedErr:    false,
			expectedAmount: 100.0,
		},
		{
			name: "account not found",
			request: &models.CreateTransactionRequest{
				AccountID:       999,
				OperationTypeID: models.Purchase,
				Amount:          50.0,
			},
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository, db *sql.DB) {
				ar.On("GetByID", 999).Return(nil, fmt.Errorf("account not found"))
			},
			expectedErr: true,
		},

		{
			name: "invalid amount",
			request: &models.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: models.Purchase,
				Amount:          0,
			},
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository, db *sql.DB) {
				// No mocks needed for validation failure
			},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, _, err := sqlmock.New()
			if err != nil {
				t.Fatalf("failed to create sqlmock: %v", err)
			}
			mockTransactionRepo := new(MockTransactionRepository)
			mockAccountRepo := new(MockAccountRepository)

			tt.setupMocks(mockTransactionRepo, mockAccountRepo, db)

			transactionService := service.NewTransactionService(mockTransactionRepo, mockAccountRepo)

			response, err := transactionService.CreateTransaction(tt.request)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.Nil(t, response)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, response)
				assert.Equal(t, tt.request.AccountID, response.AccountID)
				assert.Equal(t, tt.request.OperationTypeID, response.OperationTypeID)
				assert.Equal(t, tt.expectedAmount, response.Amount)
			}

			mockTransactionRepo.AssertExpectations(t)
			mockAccountRepo.AssertExpectations(t)

		})
	}
}

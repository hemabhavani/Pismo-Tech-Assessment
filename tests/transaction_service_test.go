package tests

import (
	"fmt"
	"testing"

	"Pismo-Tech-Assessment/internal/models"
	"Pismo-Tech-Assessment/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTransactionRepository is a mock implementation of TransactionRepository
type MockTransactionRepository struct {
	mock.Mock
}

func (m *MockTransactionRepository) Create(transaction *models.Transaction) error {
	args := m.Called(transaction)
	return args.Error(0)
}

func TestTransactionService_CreateTransaction(t *testing.T) {
	tests := []struct {
		name           string
		request        *models.CreateTransactionRequest
		setupMocks     func(*MockTransactionRepository, *MockAccountRepository)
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
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository) {
				account := &models.Account{AccountID: 1, DocumentNumber: "12345678900"}

				ar.On("GetByID", 1).Return(account, nil)

				tr.On("Create", mock.AnythingOfType("*models.Transaction")).Return(nil).Run(func(args mock.Arguments) {
					transaction := args.Get(0).(*models.Transaction)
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
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository) {
				account := &models.Account{AccountID: 1, DocumentNumber: "12345678900"}

				ar.On("GetByID", 1).Return(account, nil)

				tr.On("Create", mock.AnythingOfType("*models.Transaction")).Return(nil).Run(func(args mock.Arguments) {
					transaction := args.Get(0).(*models.Transaction)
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
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository) {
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
			setupMocks: func(tr *MockTransactionRepository, ar *MockAccountRepository) {
				// No mocks needed for validation failure
			},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockTransactionRepo := new(MockTransactionRepository)
			mockAccountRepo := new(MockAccountRepository)

			tt.setupMocks(mockTransactionRepo, mockAccountRepo)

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

package tests

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"Pismo-Tech-Assessment/internal/models"
	"Pismo-Tech-Assessment/internal/service"
)

// MockAccountRepository is a mock implementation of AccountRepository
type MockAccountRepository struct {
	mock.Mock
}

func (m *MockAccountRepository) Create(account *models.Account) error {
	args := m.Called(account)
	return args.Error(0)
}

func (m *MockAccountRepository) GetByID(id int) (*models.Account, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Account), args.Error(1)
}

func (m *MockAccountRepository) GetByDocumentNumber(documentNumber string) (*models.Account, error) {
	args := m.Called(documentNumber)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Account), args.Error(1)
}

func TestAccountService_CreateAccount(t *testing.T) {
	tests := []struct {
		name        string
		request     *models.CreateAccountRequest
		setupMocks  func(*MockAccountRepository)
		expectedErr bool
	}{
		{
			name: "successful account creation",
			request: &models.CreateAccountRequest{
				DocumentNumber: "12345678900",
			},
			setupMocks: func(m *MockAccountRepository) {
				m.On("GetByDocumentNumber", "12345678900").Return(nil, fmt.Errorf("account not found"))
				m.On("Create", mock.AnythingOfType("*models.Account")).Return(nil).Run(func(args mock.Arguments) {
					account := args.Get(0).(*models.Account)
					account.AccountID = 1
				})
			},
			expectedErr: false,
		},
		{
			name: "account with duplicate document number",
			request: &models.CreateAccountRequest{
				DocumentNumber: "12345678900",
			},
			setupMocks: func(m *MockAccountRepository) {
				existingAccount := &models.Account{
					AccountID:      1,
					DocumentNumber: "12345678900",
				}
				m.On("GetByDocumentNumber", "12345678900").Return(existingAccount, nil)
			},
			expectedErr: true,
		},
		{
			name: "empty document number",
			request: &models.CreateAccountRequest{
				DocumentNumber: "",
			},
			setupMocks: func(m *MockAccountRepository) {
				// No mocks needed for validation failure
			},
			expectedErr: true,
		},
		{
			name: "short document number",
			request: &models.CreateAccountRequest{
				DocumentNumber: "12",
			},
			setupMocks: func(m *MockAccountRepository) {
				// No mocks needed for validation failure
			},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockAccountRepository)
			tt.setupMocks(mockRepo)

			accountService := service.NewAccountService(mockRepo)

			response, err := accountService.CreateAccount(tt.request)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.Nil(t, response)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, response)
				assert.Equal(t, tt.request.DocumentNumber, response.DocumentNumber)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAccountService_GetAccount(t *testing.T) {
	tests := []struct {
		name        string
		accountID   int
		setupMocks  func(*MockAccountRepository)
		expectedErr bool
	}{
		{
			name:      "successful account retrieval",
			accountID: 1,
			setupMocks: func(m *MockAccountRepository) {
				account := &models.Account{
					AccountID:      1,
					DocumentNumber: "12345678900",
				}
				m.On("GetByID", 1).Return(account, nil)
			},
			expectedErr: false,
		},
		{
			name:      "account not found",
			accountID: 999,
			setupMocks: func(m *MockAccountRepository) {
				m.On("GetByID", 999).Return(nil, fmt.Errorf("account not found"))
			},
			expectedErr: true,
		},
		{
			name:      "invalid account ID",
			accountID: 0,
			setupMocks: func(m *MockAccountRepository) {
				// No mocks needed for validation failure
			},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockAccountRepository)
			tt.setupMocks(mockRepo)

			accountService := service.NewAccountService(mockRepo)

			response, err := accountService.GetAccount(tt.accountID)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.Nil(t, response)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, response)
				assert.Equal(t, tt.accountID, response.AccountID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
} 
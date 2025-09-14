package tests

import (
	"testing"

	"Pismo-Tech-Assessment/internal/models"

	"github.com/stretchr/testify/assert"
)

func TestIsDebitOperation(t *testing.T) {
	tests := []struct {
		name          string
		operationType int
		expected      bool
	}{
		{
			name:          "purchase is debit",
			operationType: models.Purchase,
			expected:      true,
		},
		{
			name:          "installment purchase is debit",
			operationType: models.InstallmentPurchase,
			expected:      true,
		},
		{
			name:          "withdrawal is debit",
			operationType: models.Withdrawal,
			expected:      true,
		},
		{
			name:          "payment is not debit",
			operationType: models.Payment,
			expected:      false,
		},
		{
			name:          "unknown operation type is not debit",
			operationType: 999,
			expected:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := models.IsDebitOperation(tt.operationType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestOperationTypeConstants(t *testing.T) {
	// Test that operation type constants have expected values
	assert.Equal(t, 1, models.Purchase)
	assert.Equal(t, 2, models.InstallmentPurchase)
	assert.Equal(t, 3, models.Withdrawal)
	assert.Equal(t, 4, models.Payment)

	// Test that operation type descriptions have expected values
	assert.Equal(t, "PURCHASE", models.PurchaseDesc)
	assert.Equal(t, "INSTALLMENT PURCHASE", models.InstallmentPurchaseDesc)
	assert.Equal(t, "WITHDRAWAL", models.WithdrawalDesc)
	assert.Equal(t, "PAYMENT", models.PaymentDesc)
}

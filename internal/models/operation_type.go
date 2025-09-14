package models

import "time"

// OperationType represents an operation type entity
type OperationType struct {
	OperationTypeID int    `json:"operation_type_id" db:"operation_type_id"`
	Description     string `json:"description" db:"description"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// Operation type constants
const (
	Purchase           = 1
	InstallmentPurchase = 2
	Withdrawal         = 3
	Payment           = 4
)

// Operation type descriptions
const (
	PurchaseDesc           = "PURCHASE"
	InstallmentPurchaseDesc = "INSTALLMENT PURCHASE"
	WithdrawalDesc         = "WITHDRAWAL"
	PaymentDesc           = "PAYMENT"
)

// IsDebitOperation checks if the operation type is a debit operation
func IsDebitOperation(operationType int) bool {
	return operationType == Purchase || operationType == InstallmentPurchase || operationType == Withdrawal
} 
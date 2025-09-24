package models

import "time"

// Transaction represents a transaction entity
type Transaction struct {
	TransactionID   int       `json:"transaction_id" db:"transaction_id"`
	AccountID       int       `json:"account_id" db:"account_id"`
	OperationTypeID int       `json:"operation_type_id" db:"operation_type_id"`
	Amount          float64   `json:"amount" db:"amount"`
	Balance         float64   `json:"balance" db:"balance"`
	EventDate       time.Time `json:"event_date" db:"event_date"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// CreateTransactionRequest represents the request body for creating a transaction
type CreateTransactionRequest struct {
	AccountID       int     `json:"account_id" validate:"required"`
	OperationTypeID int     `json:"operation_type_id" validate:"required"`
	Amount          float64 `json:"amount" validate:"required,gt=0"`
}

// TransactionResponse represents the response for transaction operations
type TransactionResponse struct {
	TransactionID   int       `json:"transaction_id"`
	AccountID       int       `json:"account_id"`
	OperationTypeID int       `json:"operation_type_id"`
	Amount          float64   `json:"amount"`
	Balance         float64   `json:"balance"`
	EventDate       time.Time `json:"event_date"`
}

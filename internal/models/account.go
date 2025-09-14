package models

import "time"

// Account represents an account entity
type Account struct {
	AccountID      int    `json:"account_id" db:"account_id"`
	DocumentNumber string `json:"document_number" db:"document_number"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// CreateAccountRequest represents the request body for creating an account
type CreateAccountRequest struct {
	DocumentNumber string `json:"document_number" validate:"required"`
}

// AccountResponse represents the response for account operations
type AccountResponse struct {
	AccountID      int    `json:"account_id"`
	DocumentNumber string `json:"document_number"`
} 
package handler

import (
	"strings"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string `json:"message"`
}

// isValidationError checks if an error is a validation error
func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	
	errorMsg := strings.ToLower(err.Error())
	validationKeywords := []string{
		"invalid",
		"required",
		"must be",
		"cannot be",
		"validation",
		"bad request",
		"already exists",
	}
	
	for _, keyword := range validationKeywords {
		if strings.Contains(errorMsg, keyword) {
			return true
		}
	}
	
	return false
}

// isNotFoundError checks if an error is a not found error
func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	
	errorMsg := strings.ToLower(err.Error())
	notFoundKeywords := []string{
		"not found",
		"does not exist",
		"no rows",
	}
	
	for _, keyword := range notFoundKeywords {
		if strings.Contains(errorMsg, keyword) {
			return true
		}
	}
	
	return false
} 
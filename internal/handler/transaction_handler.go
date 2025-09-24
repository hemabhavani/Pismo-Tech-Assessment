package handler

import (
	"net/http"
	"strconv"

	"Pismo-Tech-Assessment/internal/models"
	"Pismo-Tech-Assessment/internal/service"

	"github.com/gin-gonic/gin"
)

// TransactionHandler handles HTTP requests for transactions
type TransactionHandler struct {
	transactionService service.TransactionService
}

// NewTransactionHandler creates a new transaction handler
func NewTransactionHandler(transactionService service.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
	}
}

// CreateTransaction creates a new transaction
// @Summary Create a new transaction
// @Description Create a new transaction for an account
// @Tags transactions
// @Accept json
// @Produce json
// @Param transaction body models.CreateTransactionRequest true "Transaction creation request"
// @Success 201 {object} models.TransactionResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var request models.CreateTransactionRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request body: " + err.Error(),
		})
		return
	}

	response, err := h.transactionService.CreateTransaction(&request)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if isValidationError(err) || isNotFoundError(err) {
			statusCode = http.StatusBadRequest
		}

		c.JSON(statusCode, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetTransactionsByAccount retrieves all transactions for an account
// @Summary Get transactions by account ID
// @Description Retrieve all transactions for a specific account
// @Tags transactions
// @Accept json
// @Produce json
// @Param accountId path int true "Account ID"
// @Success 200 {array} models.TransactionResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /accounts/{accountId}/transactions [get]
func (h *TransactionHandler) GetTransactionsByAccount(c *gin.Context) {
	accountIDStr := c.Param("accountId")

	accountID, err := strconv.Atoi(accountIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid account ID",
		})
		return
	}

	response, err := h.transactionService.GetTransactionsByAccount(accountID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if isNotFoundError(err) {
			statusCode = http.StatusNotFound
		} else if isValidationError(err) {
			statusCode = http.StatusBadRequest
		}

		c.JSON(statusCode, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

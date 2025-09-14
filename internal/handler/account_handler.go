package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"Pismo-Tech-Assessment/internal/models"
	"Pismo-Tech-Assessment/internal/service"
)

// AccountHandler handles HTTP requests for accounts
type AccountHandler struct {
	accountService service.AccountService
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(accountService service.AccountService) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

// CreateAccount creates a new account
// @Summary Create a new account
// @Description Create a new account with a document number
// @Tags accounts
// @Accept json
// @Produce json
// @Param account body models.CreateAccountRequest true "Account creation request"
// @Success 201 {object} models.AccountResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /accounts [post]
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var request models.CreateAccountRequest
	
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request body: " + err.Error(),
		})
		return
	}

	response, err := h.accountService.CreateAccount(&request)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if isValidationError(err) {
			statusCode = http.StatusBadRequest
		}
		
		c.JSON(statusCode, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetAccount retrieves an account by ID
// @Summary Get an account by ID
// @Description Retrieve an account using its ID
// @Tags accounts
// @Accept json
// @Produce json
// @Param accountId path int true "Account ID"
// @Success 200 {object} models.AccountResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /accounts/{accountId} [get]
func (h *AccountHandler) GetAccount(c *gin.Context) {
	accountIDStr := c.Param("accountId")
	
	accountID, err := strconv.Atoi(accountIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid account ID",
		})
		return
	}

	response, err := h.accountService.GetAccount(accountID)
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
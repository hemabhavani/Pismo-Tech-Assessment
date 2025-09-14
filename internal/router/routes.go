package router

import (
	"Pismo-Tech-Assessment/internal/handler"

	"github.com/gin-gonic/gin"
)

// SetupV1Routes configures all v1 API routes
func SetupV1Routes(rg *gin.RouterGroup, config *RouterConfig) {
	setupAccountRoutes(rg, config.AccountHandler)
	setupTransactionRoutes(rg, config.TransactionHandler)
}

// setupAccountRoutes configures account-related routes
func setupAccountRoutes(rg *gin.RouterGroup, handler *handler.AccountHandler) {
	accounts := rg.Group("/accounts")
	{
		accounts.POST("", handler.CreateAccount)
		accounts.GET("/:accountId", handler.GetAccount)
		// Note: /accounts/:accountId/transactions is handled in setupTransactionRoutes
		// for better separation of concerns
	}
}

// setupTransactionRoutes configures transaction-related routes
func setupTransactionRoutes(rg *gin.RouterGroup, handler *handler.TransactionHandler) {
	transactions := rg.Group("/transactions")
	{
		transactions.POST("", handler.CreateTransaction)
	}

}

// SetupHealthRoutes configures health check routes
func SetupHealthRoutes(router *gin.Engine) {
	router.GET("/health", healthCheckHandler)
}

// healthCheckHandler handles health check requests
func healthCheckHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "healthy",
	})
}

package router

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"Pismo-Tech-Assessment/docs"
	"Pismo-Tech-Assessment/internal/handler"
)

// RouterConfig holds the configuration for the router
type RouterConfig struct {
	AccountHandler     *handler.AccountHandler
	TransactionHandler *handler.TransactionHandler
}

// SetupRouter initializes and configures all routes
func SetupRouter(config *RouterConfig) *gin.Engine {
	// Initialize Gin router
	router := gin.Default()

	// Health check endpoint
	SetupHealthRoutes(router)

	// API v1 routes
	v1 := router.Group("/api/v1")
	SetupV1Routes(v1, config)

	// Swagger documentation
	docs.SwaggerInfo.BasePath = "/api/v1"
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
} 
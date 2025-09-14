package main

import (
	"log"
	"os"

	"Pismo-Tech-Assessment/internal/database"
	"Pismo-Tech-Assessment/internal/handler"
	"Pismo-Tech-Assessment/internal/repository"
	"Pismo-Tech-Assessment/internal/router"
	"Pismo-Tech-Assessment/internal/service"
)

// @title           Pismo Assignment API
// @version         1.0
// @description     This is a simple REST API for managing accounts and transactions
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

func main() {
	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.CloseDB()

	// Run database migrations
	if err := database.RunMigrations(); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize repositories
	accountRepo := repository.NewAccountRepository(database.DB)
	transactionRepo := repository.NewTransactionRepository(database.DB)

	// Initialize services
	accountService := service.NewAccountService(accountRepo)
	transactionService := service.NewTransactionService(transactionRepo, accountRepo)

	// Initialize handlers
	accountHandler := handler.NewAccountHandler(accountService)
	transactionHandler := handler.NewTransactionHandler(transactionService)

	// Setup router with all routes and middleware
	routerConfig := &router.RouterConfig{
		AccountHandler:     accountHandler,
		TransactionHandler: transactionHandler,
	}
	appRouter := router.SetupRouter(routerConfig)

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	log.Printf("Swagger documentation available at http://localhost:%s/swagger/index.html", port)

	if err := appRouter.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// getEnv gets environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

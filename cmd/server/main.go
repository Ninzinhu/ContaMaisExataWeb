package main

import (
	"log"

	"github.com/contamaisexata/web-api/config"
	"github.com/contamaisexata/web-api/docs"
	authImpl "github.com/contamaisexata/web-api/internal/domain/auth"
	dashboardImpl "github.com/contamaisexata/web-api/internal/domain/dashboard"
	goalImpl "github.com/contamaisexata/web-api/internal/domain/goal"
	investmentImpl "github.com/contamaisexata/web-api/internal/domain/investment"
	reportsImpl "github.com/contamaisexata/web-api/internal/domain/reports"
	transactionImpl "github.com/contamaisexata/web-api/internal/domain/transaction"
	userImpl "github.com/contamaisexata/web-api/internal/domain/user"
	"github.com/contamaisexata/web-api/internal/infrastructure/database"
	goalRepo "github.com/contamaisexata/web-api/internal/infrastructure/goal"
	investmentRepo "github.com/contamaisexata/web-api/internal/infrastructure/investment"
	transactionRepo "github.com/contamaisexata/web-api/internal/infrastructure/transaction"
	userRepo "github.com/contamaisexata/web-api/internal/infrastructure/user"
	"github.com/contamaisexata/web-api/internal/routes"
	"github.com/contamaisexata/web-api/internal/utils"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title ContaMaisExata API
// @version 1.0
// @description This is a personal finance management API.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize JWT
	utils.InitJWT(cfg.JWTSecret)

	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	userRepository := userRepo.NewRepository()
	transactionRepository := transactionRepo.NewRepository()
	categoryRepository := transactionRepo.NewCategoryRepository()
	goalRepository := goalRepo.NewRepository()
	investmentRepository := investmentRepo.NewRepository()
	investmentHistoryRepository := investmentRepo.NewHistoryRepository()

	// Initialize services
	userService := userImpl.NewService(userRepository)
	authService := authImpl.NewService(userService)
	transactionService := transactionImpl.NewService(transactionRepository)
	categoryService := transactionImpl.NewCategoryService(categoryRepository)
	goalService := goalImpl.NewService(goalRepository)
	investmentService := investmentImpl.NewService(investmentRepository, investmentHistoryRepository)
	dashboardService := dashboardImpl.NewService(transactionRepository, goalRepository, investmentRepository)
	reportsService := reportsImpl.NewService(transactionRepository, categoryRepository, investmentRepository)

	// Setup routes
	r := routes.SetupRoutes(
		authService,
		userService,
		transactionService,
		categoryService,
		goalService,
		investmentService,
		dashboardService,
		reportsService,
	)

	// Swagger endpoint
	docs.SwaggerInfo.BasePath = "/api/v1"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start server
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

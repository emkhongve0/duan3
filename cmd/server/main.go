package main

import (
	"e-commerce-backend/config"
	_ "e-commerce-backend/docs" // Swagger docs
	blacklistRepo "e-commerce-backend/internal/blacklist/repository/postgres"
	blacklistUsecase "e-commerce-backend/internal/blacklist/usecase"
	cartHttp "e-commerce-backend/internal/cart/delivery/http"
	cartRepo "e-commerce-backend/internal/cart/repository/postgres"
	cartUsecase "e-commerce-backend/internal/cart/usecase"
	categoryHttp "e-commerce-backend/internal/category/delivery/http"
	categoryRepo "e-commerce-backend/internal/category/repository/postgres"
	categoryUsecase "e-commerce-backend/internal/category/usecase"
	flashsaleHttp "e-commerce-backend/internal/flashsale/delivery/http"
	flashsaleRepo "e-commerce-backend/internal/flashsale/repository/postgres"
	flashsaleUsecase "e-commerce-backend/internal/flashsale/usecase"
	orderHttp "e-commerce-backend/internal/order/delivery/http"
	orderRepo "e-commerce-backend/internal/order/repository/postgres"
	orderUsecase "e-commerce-backend/internal/order/usecase"
	otpRepo "e-commerce-backend/internal/otp/repository/postgres"
	otpUsecase "e-commerce-backend/internal/otp/usecase"
	"e-commerce-backend/internal/platform/database"
	"e-commerce-backend/internal/platform/email"
	"e-commerce-backend/internal/platform/middleware"
	productHttp "e-commerce-backend/internal/product/delivery/http"
	productRepo "e-commerce-backend/internal/product/repository/postgres"
	productUsecase "e-commerce-backend/internal/product/usecase"
	userHttp "e-commerce-backend/internal/user/delivery/http"
	userRepo "e-commerce-backend/internal/user/repository/postgres"
	userUsecase "e-commerce-backend/internal/user/usecase"
	voucherHttp "e-commerce-backend/internal/voucher/delivery/http"
	voucherRepo "e-commerce-backend/internal/voucher/repository/postgres"
	voucherUsecase "e-commerce-backend/internal/voucher/usecase"
	"e-commerce-backend/pkg/logger"
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// @title 			API E-commerce Bán Hàng
// @version 		1.0
// @description 	Đây là tài liệu API cho dự án E-commerce.

// @contact.name 	API Support
// @contact.email support@swagger.io

// @license.name 	Apache 2.0
// @license.url 	http://www.apache.org/licenses/LICENSE-2.0.html

// @host 			localhost:8080
// @BasePath 		/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and a JWT token.
func main() {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatalf("cannot load config: %v", err)
	}

	appLogger, err := logger.NewZapLogger()
	if err != nil {
		log.Fatalf("cannot create logger: %v", err)
	}
	defer appLogger.Sync()

	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		appLogger.Error("cannot connect to db", err, zap.Error(err))
	}

	// --- DEPENDENCY INJECTION (ĐÃ SẮP XẾP LẠI THỨ TỰ) ---

	// Khởi tạo Email Sender trước tiên
	emailSender := email.NewConsoleSender()

	// User DI
	userRepository := userRepo.NewPostgresUserRepository(db)
	userUsecase := userUsecase.NewUserUsecase(userRepository, cfg, emailSender)
	userHandler := userHttp.NewUserHandler(userUsecase)

	// Product DI
	productRepository := productRepo.NewPostgresProductRepository(db)
	productUsecaseInstance := productUsecase.NewProductUsecase(productRepository)
	productHandler := productHttp.NewProductHandler(productUsecaseInstance)

	// Search DI
	searchUsecase := productUsecase.NewSearchUsecase(productRepository)
	searchHandler := productHttp.NewSearchHandler(searchUsecase)

	// FlashSale DI
	flashsaleRepository := flashsaleRepo.NewPostgresFlashSaleRepository(db)
	flashsaleUsecase := flashsaleUsecase.NewFlashSaleUsecase(flashsaleRepository, productRepository)
	flashsaleHandler := flashsaleHttp.NewFlashSaleHandler(flashsaleUsecase)

	// Cart DI
	cartRepository := cartRepo.NewPostgresCartRepository(db)
	cartUsecase := cartUsecase.NewCartUsecase(cartRepository, productRepository, flashsaleRepository)
	cartHandler := cartHttp.NewCartHandler(cartUsecase)

	// Voucher DI
	voucherRepository := voucherRepo.NewPostgresVoucherRepository(db)
	voucherUsecase := voucherUsecase.NewVoucherUsecase(voucherRepository, cartUsecase, appLogger)
	voucherHandler := voucherHttp.NewVoucherHandler(voucherUsecase, appLogger)

	// Category DI
	categoryRepository := categoryRepo.NewPostgresCategoryRepository(db)
	categoryUsecase := categoryUsecase.NewCategoryUsecase(categoryRepository)
	categoryHandler := categoryHttp.NewCategoryHandler(categoryUsecase)

	// Blacklist DI
	blacklistRepository := blacklistRepo.NewPostgresBlacklistRepository(db)
	blacklistUsecase := blacklistUsecase.NewBlacklistUsecase(blacklistRepository)

	// OTP DI
	otpRepository := otpRepo.NewPostgresOTPRepository(db)
	otpUsecase := otpUsecase.NewOTPUsecase(otpRepository)

	// Order DI (Phải khởi tạo sau OTP DI)
	orderRepository := orderRepo.NewPostgresOrderRepository(db)
	orderUsecase := orderUsecase.NewOrderUsecase(orderRepository, cartUsecase, productRepository, flashsaleRepository, voucherUsecase, otpUsecase)
	orderHandler := orderHttp.NewOrderHandler(orderUsecase)

	// === THÊM MỚI: Khởi tạo middleware CAPTCHA ===
	captchaMiddleware := middleware.CaptchaMiddleware()

	// --- ROUTER SETUP ---
	router := gin.Default()
	router.Use(middleware.ProgressiveTimeoutMiddleware())
	router.Use(middleware.BlacklistMiddleware(blacklistUsecase))
	router.Use(middleware.AuditLogMiddleware(appLogger))
	router.Use(middleware.ErrorHandler())
	router.Use(middleware.SecurityHeaders())
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	rateLimitMiddleware := middleware.RateLimiterMiddleware("10-M")
	orderCreationRateLimit := middleware.RateLimiterMiddleware("5-M")

	apiV1 := router.Group("/v1")

	// --- User Routes ---
	publicUserRoutes := apiV1.Group("/users")
	{
		// === Các route nhạy cảm cần cả Rate Limit và CAPTCHA ===
		// Tạo một nhóm con để áp dụng middleware cho cả đăng ký và đăng nhập.
		authActionRoutes := publicUserRoutes.Group("")
		authActionRoutes.Use(rateLimitMiddleware, captchaMiddleware)
		{
			// POST /v1/users -> Đăng ký người dùng mới
			authActionRoutes.POST("", userHandler.CreateUser)
			// POST /v1/users/login -> Đăng nhập
			authActionRoutes.POST("/login", userHandler.Login)
		}

		publicUserRoutes.POST("/request-verification", userHandler.RequestVerificationEmail)
		// Route làm mới token chỉ cần rate limit
		publicUserRoutes.POST("/refresh", rateLimitMiddleware, userHandler.RefreshToken)

		// === ROUTE MỚI: Xác thực email ===
		// Route này không cần middleware bảo vệ vì token đã là một chuỗi ngẫu nhiên,
		// khó đoán và chỉ dùng một lần.
		publicUserRoutes.GET("/verify-email", userHandler.VerifyEmail)
	}

	// Các route private cho người dùng đã đăng nhập (giữ nguyên logic của bạn)
	privateUserRoutes := apiV1.Group("/users")
	privateUserRoutes.Use(userHttp.AuthMiddleware(cfg))
	{
		privateUserRoutes.GET("/me", userHandler.GetMyProfile)
		privateUserRoutes.POST("/logout", userHandler.Logout)
		privateUserRoutes.GET("/me/viewed-products", userHandler.GetViewedProducts)
	}

	// --- Product Routes ---
	productRoutes := apiV1.Group("/products")
	{
		// Public routes
		productRoutes.GET("/:id/suggestions", productHandler.GetSuggestedProducts)
		productRoutes.GET("/new-arrivals", productHandler.ListNewArrivals)
		productRoutes.GET("", productHandler.ListProducts)
		productRoutes.GET("/:id", productHandler.GetProductDetails)
		productRoutes.GET("/search", searchHandler.SearchProducts)
		productRoutes.GET("/suggestions", searchHandler.GetSearchSuggestions)

		// Private routes
		privateProductRoutes := productRoutes.Group("")
		privateProductRoutes.Use(userHttp.AuthMiddleware(cfg))
		{
			privateProductRoutes.POST("/:id/view", productHandler.RecordView)
		}

		// Admin routes
		adminProductRoutes := productRoutes.Group("")
		adminProductRoutes.Use(userHttp.AuthMiddleware(cfg), middleware.AdminMiddleware())
		{
			adminProductRoutes.POST("", productHandler.CreateProduct)
			adminProductRoutes.PUT("/:id", productHandler.UpdateProduct)
			adminProductRoutes.DELETE("/:id", productHandler.DeleteProduct)
		}
	}

	// --- Cart Routes ---
	cartRoutes := apiV1.Group("/cart")
	cartRoutes.Use(userHttp.AuthMiddleware(cfg))
	{
		cartRoutes.GET("", cartHandler.GetCart)
		cartRoutes.POST("/items", cartHandler.AddToCart)
		cartRoutes.PUT("/items/:itemId", cartHandler.UpdateItemQuantity)
		cartRoutes.DELETE("/items/:itemId", cartHandler.RemoveItem)
	}

	// --- Voucher Routes ---
	adminVoucherRoutes := apiV1.Group("/vouchers")
	adminVoucherRoutes.Use(userHttp.AuthMiddleware(cfg), middleware.AdminMiddleware())
	{
		adminVoucherRoutes.POST("", voucherHandler.Create)
		adminVoucherRoutes.POST("/bulk", voucherHandler.BulkCreate)
		adminVoucherRoutes.PUT("/:id", voucherHandler.Update)
		adminVoucherRoutes.PATCH("/:id/status", voucherHandler.UpdateStatus)
		adminVoucherRoutes.DELETE("/:id", voucherHandler.Delete)
	}
	clientVoucherRoutes := apiV1.Group("")
	clientVoucherRoutes.Use(userHttp.AuthMiddleware(cfg))
	{
		clientVoucherRoutes.GET("/vouchers", voucherHandler.ListAvailable)
		clientVoucherRoutes.POST("/cart/apply-voucher", voucherHandler.ApplyToCart)
	}

	// --- Order Routes ---
	orderRoutes := apiV1.Group("/orders")
	{
		// Public Routes
		orderRoutes.POST("/track/request-otp", orderHandler.RequestTrackingOTP)
		orderRoutes.POST("/track", orderHandler.TrackOrderPublic)

		// Private Routes
		privateOrderRoutes := orderRoutes.Group("")
		privateOrderRoutes.Use(userHttp.AuthMiddleware(cfg))
		{
			privateOrderRoutes.POST("", orderCreationRateLimit, orderHandler.CreateOrder)
			privateOrderRoutes.GET("", orderHandler.ListOrders)
			privateOrderRoutes.PATCH("/:id/cancel", orderHandler.CancelOrder)
			privateOrderRoutes.POST("/:id/repeat", orderHandler.RepeatOrder)
			privateOrderRoutes.POST("/:id/return", orderHandler.CreateReturnRequest)
			privateOrderRoutes.GET("/:id/invoice", orderHandler.GenerateInvoice)
		}
	}

	// --- Category Routes ---
	categoryRoutes := apiV1.Group("/categories")
	{
		// Public routes
		categoryRoutes.GET("", categoryHandler.ListCategories)
		categoryRoutes.GET("/:id", categoryHandler.GetCategory)

		// Admin routes
		adminCategoryRoutes := categoryRoutes.Group("")
		adminCategoryRoutes.Use(userHttp.AuthMiddleware(cfg), middleware.AdminMiddleware())
		{
			adminCategoryRoutes.POST("", categoryHandler.CreateCategory)
			adminCategoryRoutes.PUT("/:id", categoryHandler.UpdateCategory)
			adminCategoryRoutes.DELETE("/:id", categoryHandler.DeleteCategory)
		}
	}

	// --- FlashSale Routes ---
	flashsaleRoutes := apiV1.Group("/flash-sales")
	{
		// Public
		flashsaleRoutes.GET("", flashsaleHandler.GetActive)

		// Admin
		adminFSRoutes := flashsaleRoutes.Group("")
		adminFSRoutes.Use(userHttp.AuthMiddleware(cfg), middleware.AdminMiddleware())
		{
			adminFSRoutes.POST("", flashsaleHandler.Create)
			adminFSRoutes.POST("/:id/products", flashsaleHandler.AddProduct)
		}
	}

	// --- Run Server ---
	log.Printf("Server is running on port %s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		appLogger.Fatal("failed to run server", err, zap.Error(err))
	}
}

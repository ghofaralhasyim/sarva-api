package main

import (
	"fmt"
	"log"
	"os"
	"sarvaapi/config"
	"sarvaapi/database"
	"sarvaapi/handler"
	"sarvaapi/middleware"
	"sarvaapi/repository"
	"sarvaapi/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("failed load config: %s", err.Error()))
	}

	db := database.InitDB(cfg)

	// Initialize repositories
	roomRepo := repository.NewRoomRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	extraRepo := repository.NewExtraOptionRepository(db)
	adminRepo := repository.NewAdminRepository(db)
	voucherRepo := repository.NewVoucherRepository(db)
	rstPassword := repository.NewPasswordResetRepository(db)

	// Initialize services
	emailService := service.NewEmailService(cfg)
	xenditService := service.NewXenditService(cfg)
	bookingService := service.NewBookingService(bookingRepo, roomRepo, paymentRepo, extraRepo, voucherRepo, xenditService, emailService, cfg)
	paymentService := service.NewPaymentService(paymentRepo, bookingRepo, emailService, cfg)
	authService := service.NewAuthService(adminRepo, cfg)
	voucherService := service.NewVoucherService(voucherRepo)
	roomService := service.NewRoomService(roomRepo)
	mailService := service.NewMailer(*cfg.SMTP)

	rstPwdLink := os.Getenv("RESET_PASSWORD_URL")
	rstPassService := service.NewForgotPasswordService(adminRepo, rstPassword, mailService, rstPwdLink)

	// Initialize handlers
	roomHandler := handler.NewRoomHandler(roomRepo, roomService)
	bookingHandler := handler.NewBookingHandler(bookingService)
	paymentHandler := handler.NewPaymentHandler(paymentService)
	extraHandler := handler.NewExtraOptionHandler(extraRepo)
	authHandler := handler.NewAuthHandler(authService)
	voucherHandler := handler.NewVoucherHandler(voucherService)
	rstPwdHandler := handler.NewForgotPasswordHandler(rstPassService)

	// Setup router
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	api := r.Group("/api/v1")
	{
		// Public endpoints
		// Room endpoints
		rooms := api.Group("/rooms")
		{
			rooms.GET("", roomHandler.GetAvailableRooms)
			rooms.GET("/:id", roomHandler.GetRoomByID)
		}

		// Extra options endpoints
		extras := api.Group("/extra-options")
		{
			extras.GET("", extraHandler.GetAllExtraOptions)
		}

		// Booking endpoints (public - create and get single booking)
		bookings := api.Group("/bookings")
		{
			bookings.POST("", bookingHandler.CreateBooking)
			bookings.GET("/:id", bookingHandler.GetBooking)
			bookings.GET("/details/:id", bookingHandler.GetByCode)
		}

		vouchers := api.Group("/vouchers")
		{
			vouchers.POST("/validate", voucherHandler.ValidateVoucher)
		}

		// Payment callback from Xendit
		webhooks := api.Group("/webhooks")
		{
			webhooks.POST("/xendit", paymentHandler.XenditCallback)
		}

		// Protected admin endpoints
		admin := api.Group("/admin")
		admin.POST("/login", authHandler.Login)

		admin.Use(middleware.AuthMiddleware(cfg))
		{
			// Admin management
			admin.POST("/admins", authHandler.CreateAdmin)

			// Admin booking management
			admin.GET("/bookings", bookingHandler.GetAllBookings)
			admin.DELETE("/bookings/:id", bookingHandler.DeleteBooking)

			// Admin voucher management
			admin.POST("/vouchers", voucherHandler.CreateVoucher)
			admin.PUT("/vouchers/:id", voucherHandler.UpdateVoucher)
			admin.GET("/vouchers", voucherHandler.GetAllVouchers)
			admin.GET("/vouchers/:id", voucherHandler.GetVoucherByID)
			admin.DELETE("/vouchers/:id", voucherHandler.DeleteVoucher)

			// Admin room management
			admin.PUT("/rooms/:id", roomHandler.UpdateRoom)
		}

		auth := api.Group("/auth")
		{
			auth.POST("/forgot-password", rstPwdHandler.RequestReset)
			auth.GET("/reset-password/verify", rstPwdHandler.VerifyResetToken)
			auth.POST("/reset-password", rstPwdHandler.ResetPassword)
		}
	}

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

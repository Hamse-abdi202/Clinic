package main

import (
	"log"

	"clinic-system/handlers"
	config "clinic-system/infra"
	"clinic-system/repository"
	"clinic-system/routes"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

func main() {

	// =====================================================
	// LOAD ENVIRONMENT
	// =====================================================

	config.LoadEnv()

	// =====================================================
	// CONNECT DATABASE
	// =====================================================

	config.ConnectDB()

	// =====================================================
	// GIN MODE
	// =====================================================

	gin.SetMode(gin.ReleaseMode)

	// =====================================================
	// AUTH
	// =====================================================

	authRepo := repository.NewAuthRepository(
		config.DB,
	)

	authService := services.NewAuthService(
		authRepo,
	)

	passwordService := services.NewPasswordService(
		authRepo,
	)

	authHandler := handlers.NewAuthHandler(
		authService,
		passwordService,
	)

	// =====================================================
	// DOCTOR
	// =====================================================

	doctorRepo := repository.NewDoctorRepository(
		config.DB,
	)

	doctorService := services.NewDoctorService(
		doctorRepo,
	)

	doctorHandler := handlers.NewDoctorHandler(
		doctorService,
	)

	// =====================================================
	// BOOKING
	// =====================================================

	bookingRepo := &repository.BookingRepository{}

	bookingService := &services.BookingService{
		Repo: *bookingRepo,
	}

	bookingHandler := handlers.NewBookingHandler(
		bookingService,
	)

	// =====================================================
	// PAYMENT
	// =====================================================

	paymentRepo := repository.NewPaymentRepository(
		config.DB,
	)

	paymentService := services.NewPaymentService(
		paymentRepo,
	)

	paymentHandler := handlers.NewPaymentHandler(
		paymentService,
	)

	// =====================================================
	// LAB
	// =====================================================

	labRepo := repository.NewLabRepository(
		config.DB,
	)

	labService := services.NewLabService(
		labRepo,
	)

	labHandler := handlers.NewLabHandler(
		labService,
	)

	// =====================================================
	// REPORT
	// =====================================================

	reportRepo := repository.NewReportRepository(
		config.DB,
	)

	reportService := services.NewReportService(
		reportRepo,
	)

	reportHandler := handlers.NewReportHandler(
		reportService,
	)

	// =====================================================
	// MEDICATION
	// =====================================================

	medicationRepo := repository.NewMedicationRepository(
		config.DB,
	)

	medicationService := services.NewMedicationService(
		medicationRepo,
	)

	medicationHandler := handlers.NewMedicationHandler(
		medicationService,
	)

	// =====================================================
	// PRESCRIPTION
	// =====================================================

	prescriptionRepo := repository.NewPrescriptionRepository(
		config.DB,
	)

	prescriptionService := services.NewPrescriptionService(
		prescriptionRepo,
	)

	prescriptionHandler := handlers.NewPrescriptionHandler(
		prescriptionService,
	)

	// =====================================================
	// SETUP ROUTES
	// =====================================================

	router := routes.SetupRoutes(
		authHandler,
		reportHandler,
		doctorHandler,
		bookingHandler,
		paymentHandler,
		medicationHandler,
		prescriptionHandler,
		labHandler,
	)

	// =====================================================
	// START SERVER
	// =====================================================

	log.Println(
		"🚀 Server running on http://localhost:8000",
	)

	if err := router.Run(":8000"); err != nil {
		log.Fatal(err)
	}
}

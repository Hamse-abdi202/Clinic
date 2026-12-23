package routes

import (
	"net/http"

	"clinic-system/handlers"
	"clinic-system/middleware"

	"github.com/gin-gonic/gin"
)

// =====================================================
// SETUP ROUTES
// =====================================================

func SetupRoutes(
	authHandler *handlers.AuthHandler,
	reportHandler *handlers.ReportHandler,
	doctorHandler *handlers.DoctorHandler,
	bookingHandler *handlers.BookingHandler,
	paymentHandler *handlers.PaymentHandler,
	medicationHandler *handlers.MedicationHandler,
	prescriptionHandler *handlers.PrescriptionHandler,
	labHandler *handlers.LabHandler,
) *gin.Engine {

	r := gin.Default()

	// =====================================================
	// MIDDLEWARE
	// =====================================================

	r.Use(middleware.CORS())

	// =====================================================
	// HEALTH CHECK
	// =====================================================

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Clinic API running",
		})
	})

	// =====================================================
	// AUTH ROUTES
	// =====================================================

	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/verify-otp", authHandler.VerifyOTP)
		auth.POST("/refresh", authHandler.Refresh)
		auth.POST("/forgot-password", authHandler.ForgotPassword)
		auth.POST("/verify-reset-otp", authHandler.VerifyResetOTP)
		auth.POST("/reset-password", authHandler.ResetPassword)
		auth.POST("/logout", authHandler.Logout)
	}

	// =====================================================
	// PROTECTED ROUTES
	// =====================================================

	protected := r.Group("/")
	protected.Use(middleware.Auth())

	// =====================================================
	// REPORTS
	// =====================================================

	protected.GET(
		"/reports",
		reportHandler.GetReport,
	)

	// =====================================================
	// DOCTORS
	// =====================================================

	protected.GET(
		"/doctors",
		doctorHandler.GetDoctors,
	)

	protected.POST(
		"/doctors",
		doctorHandler.CreateDoctor,
	)

	// =====================================================
	// DOCTOR BOOKINGS
	// =====================================================

	protected.GET(
		"/doctors/bookings",
		bookingHandler.GetDoctorBookings,
	)

	// =====================================================
	// BOOKINGS
	// =====================================================

	protected.GET(
		"/bookings",
		bookingHandler.GetBookings,
	)

	protected.POST(
		"/bookings",
		bookingHandler.CreateBooking,
	)

	protected.GET(
		"/bookings/search",
		bookingHandler.SearchBookings,
	)

	protected.GET(
		"/bookings/:id",
		bookingHandler.GetBookingByID,
	)

	protected.GET(
		"/bookings/:id/patient-doctor",
		bookingHandler.GetBookingPatientDoctor,
	)

	protected.PUT(
		"/bookings/:id",
		bookingHandler.UpdateBooking,
	)

	protected.PATCH(
		"/bookings/:id/check-in",
		bookingHandler.CheckInBooking,
	)

	protected.PATCH(
		"/bookings/:id/status",
		bookingHandler.UpdateBookingStatus,
	)

	protected.DELETE(
		"/bookings/:id",
		bookingHandler.DeleteBooking,
	)

	// =====================================================
	// PAYMENTS
	// =====================================================

	// GET ALL PAYMENTS
	// GET /payments
	protected.GET(
		"/payments",
		paymentHandler.GetPayments,
	)

	// CREATE PAYMENT
	// POST /payments
	protected.POST(
		"/payments",
		paymentHandler.CreatePayment,
	)

	// GET PAYMENT BY BOOKING ID
	// GET /payments/booking/:booking_id
	protected.GET(
		"/payments/booking/:booking_id",
		paymentHandler.GetPaymentByBookingID,
	)

	// =====================================================
	// MEDICATIONS
	// =====================================================

	// SEARCH MEDICATIONS
	// GET /medications/search?q=...
	protected.GET(
		"/medications/search",
		medicationHandler.SearchMedications,
	)

	// =====================================================
	// PRESCRIPTIONS
	// =====================================================

	// CREATE PRESCRIPTION
	// POST /prescriptions
	protected.POST(
		"/prescriptions",
		prescriptionHandler.CreatePrescription,
	)

	// GET PRESCRIPTIONS
	// GET /prescriptions
	protected.GET(
		"/prescriptions",
		prescriptionHandler.GetPrescriptions,
	)

	// =====================================================
	// PHARMACY
	// =====================================================

	// DISPENSE PRESCRIPTION
	// POST /pharmacy/dispense
	protected.POST(
		"/pharmacy/dispense",
		prescriptionHandler.DispensePrescription,
	)

	// =====================================================
	// LAB REQUESTS
	// =====================================================

	// GET LAB REQUESTS
	// GET /lab/requests
	protected.GET(
		"/lab/requests",
		labHandler.GetLabRequests,
	)

	// CREATE LAB REQUEST
	// POST /lab/requests
	protected.POST(
		"/lab/requests",
		labHandler.CreateLabRequest,
	)

	// =====================================================
	// LAB RESULTS
	// =====================================================

	// GET LAB RESULTS
	// GET /lab/results
	protected.GET(
		"/lab/results",
		labHandler.GetLabResults,
	)

	// ADD LAB RESULT
	// POST /lab/results
	protected.POST(
		"/lab/results",
		labHandler.AddLabResult,
	)

	// UPDATE LAB RESULT
	// PUT /lab/results
	protected.PUT(
		"/lab/results",
		labHandler.AddLabResult,
	)

	// =====================================================
	// RETURN ROUTER
	// =====================================================

	return r
}

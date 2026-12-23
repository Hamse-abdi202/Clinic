package handlers

import (
	"net/http"
	"strconv"

	"clinic-system/models"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// =====================================================
// PAYMENT HANDLER
// =====================================================
//
// PaymentHandler waa Handler-ka qaybta Payment.
//
// Shaqada Handler-ku waa:
//
// 1. Inuu qaato HTTP request
// 2. Inuu akhriyo JSON body
// 3. Inuu sameeyo basic validation
// 4. Inuu waco PaymentService
// 5. Inuu Client-ka u celiyo JSON response
//
// Handler-ku MA la shaqeeyo Database si toos ah.
//
// ❌ SQL
// ❌ PostgreSQL
// ❌ config.DB
// ❌ Repository
//
// Flow-ka guud:
//
// Frontend / Postman
//        ↓
// Payment Handler
//        ↓
// Payment Service
//        ↓
// Payment Repository
//        ↓
// PostgreSQL
//
// =====================================================

type PaymentHandler struct {

	// service wuxuu hayaa PaymentService.
	//
	// Handler-ku Service-kan ayuu u isticmaalaa
	// inuu fuliyo Payment operations-ka.
	service services.PaymentService
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewPaymentHandler wuxuu abuuraa PaymentHandler cusub.
//
// Waxaa lagu siinayaa PaymentService, si Handler-ku
// ugu xirnaado Service layer-ka.
//
// Tusaale:
//
// paymentHandler := NewPaymentHandler(paymentService)
//
// =====================================================

func NewPaymentHandler(
	service services.PaymentService,
) *PaymentHandler {

	return &PaymentHandler{
		service: service,
	}
}

// =====================================================
// CREATE PAYMENT
// POST /payments
// =====================================================
//
// Endpoint-kan waxaa loo isticmaalaa in lagu abuuro
// Payment cusub.
//
// Tusaale JSON:
//
// {
//     "booking_id": 10,
//     "amount": 100,
//     "discount": 10,
//     "paid_amount": 90,
//     "method": "cash",
//     "transaction_id": "TX123"
// }
//
// Flow:
//
// POST /payments
//       ↓
// CreatePayment()
//       ↓
// ShouldBindJSON()
//       ↓
// PaymentService
//       ↓
// PaymentRepository
//       ↓
// Database
//
// =====================================================

func (h *PaymentHandler) CreatePayment(
	c *gin.Context,
) {

	// req wuxuu kaydinayaa xogta Payment-ka
	// ee Client-ku soo diray.
	//
	// PaymentRequest waa request model-ka
	// loogu talagalay abuurista Payment.
	var req models.PaymentRequest

	// =================================================
	// BIND JSON
	// =================================================
	//
	// ShouldBindJSON wuxuu JSON body-ga request-ka
	// u beddelayaa Go struct-ka req.
	//
	// Haddii JSON-ku khaldan yahay, error ayaa dhacaya.
	if err := c.ShouldBindJSON(&req); err != nil {

		// 400 Bad Request
		//
		// Waxaa loo isticmaalaa marka request-ka
		// Client-ku soo diray aanu sax ahayn.
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",

			// err.Error() wuxuu soo celinayaa
			// faahfaahinta error-ka.
			"error": err.Error(),
		})

		// Jooji function-ka haddii JSON-ku khaldan yahay.
		return
	}

	// =================================================
	// DEBUG
	// =================================================
	//
	// Qaybtan waxaa loo isticmaalaa debugging.
	//
	// Waxay terminal-ka ku tusaysaa xogta Payment-ka
	// ee request-ka soo galay.
	//
	// Tani waxay kaa caawinaysaa inaad ogaato haddii
	// Frontend/Postman uu soo dirayo xogtii saxda ahayd.
	println("========== CREATE PAYMENT ==========")

	// Booking ID-ga Payment-ku la xiriirayo.
	println("Booking ID:", req.BookingID)

	// Lacagta guud.
	println("Amount:", req.Amount)

	// Discount-ka.
	println("Discount:", req.Discount)

	// Lacagta la bixiyay.
	println("Paid Amount:", req.PaidAmount)

	// Payment method-ka.
	//
	// Tusaale:
	// cash, card, mobile money iwm.
	println("Method:", req.Method)

	// Transaction ID-ga haddii uu jiro.
	println("Transaction ID:", req.TransactionID)

	println("====================================")

	// =================================================
	// SERVICE
	// =================================================
	//
	// Request-ka waxaa loo diraa PaymentService.
	//
	// &req:
	// Waxaa Service-ka loo dirayaa address-ka req.
	//
	// payment:
	// Payment-ka cusub ee la abuuray.
	//
	// err:
	// Error haddii operation-ku fashilmo.
	payment, err := h.service.CreatePayment(&req)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		// Error-ka terminal-ka ayaa lagu daabacayaa
		// si developer-ku u fahmi karo dhibaatada.
		println(
			"PAYMENT SERVICE ERROR:",
			err.Error(),
		)

		// 400 Bad Request
		//
		// Error-ka Service-ka ayaa Client-ka loo celinayaa.
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// =================================================
	// SUCCESS
	// =================================================
	//
	// 201 Created
	// = Payment cusub ayaa successful ahaan loo abuuray.
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "payment created successfully",

		// Payment-ka cusub ayaa response-ka lagu celinayaa.
		"data": payment,
	})
}

// =====================================================
// GET ALL PAYMENTS
// GET /payments
// =====================================================
//
// Endpoint-kan wuxuu soo celinayaa dhammaan Payments-ka.
//
// Flow:
//
// GET /payments
//       ↓
// GetPayments()
//       ↓
// PaymentService
//       ↓
// PaymentRepository
//       ↓
// PostgreSQL
//
// =====================================================

func (h *PaymentHandler) GetPayments(
	c *gin.Context,
) {

	// Service-ka ayaa laga codsanayaa dhammaan Payments-ka.
	//
	// payments = list-ka Payments-ka
	// err      = error haddii operation-ku fashilmo
	payments, err := h.service.GetPayments()

	// Haddii error dhaco.
	if err != nil {

		// 500 Internal Server Error
		//
		// Waxaa loo isticmaalaa marka server/service/database
		// uu la kulmo dhibaato.
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "failed to load payments",
			"error":   err.Error(),
		})

		return
	}

	// Haddii Payments-ka si successful ah loo helo.
	//
	// http.StatusOK = 200
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "payments loaded successfully",

		// payments = dhammaan Payments-ka.
		"data": payments,
	})
}

// =====================================================
// GET PAYMENT BY BOOKING ID
// GET /payments/booking/:booking_id
// =====================================================
//
// Endpoint-kan wuxuu raadinayaa Payment-ka
// Booking gaar ah.
//
// Tusaale:
//
// GET /payments/booking/10
//
// booking_id = 10
//
// Flow:
//
// URL
//  ↓
// c.Param("booking_id")
//  ↓
// strconv.Atoi()
//  ↓
// Validation
//  ↓
// PaymentService
//  ↓
// Repository
//  ↓
// Database
//
// =====================================================

func (h *PaymentHandler) GetPaymentByBookingID(
	c *gin.Context,
) {

	// =================================================
	// GET BOOKING ID FROM URL
	// =================================================
	//
	// c.Param("booking_id") wuxuu URL-ka ka soo
	// qaadanayaa value-ga ku jira :booking_id.
	//
	// Tusaale:
	//
	// /payments/booking/10
	//
	// c.Param("booking_id") = "10"
	//
	// Laakiin value-gaasi waa string.
	id := c.Param("booking_id")

	// =================================================
	// STRING → INT
	// =================================================
	//
	// strconv.Atoi wuxuu string-ka "10"
	// u beddelayaa integer 10.
	//
	// bookingID = 10
	// err = nil
	bookingID, err := strconv.Atoi(id)

	// =================================================
	// VALIDATION
	// =================================================
	//
	// Haddii:
	//
	// 1. ID-gu number sax ah uusan ahayn
	// 2. Ama ID-gu yahay 0 ama ka yar
	//
	// request-ka waa invalid.
	if err != nil || bookingID <= 0 {

		// 400 Bad Request
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid booking id",
		})

		return
	}

	// =================================================
	// CALL SERVICE
	// =================================================
	//
	// Booking ID-ga waxaa loo diraa PaymentService.
	//
	// Service-ka wuxuu raadinayaa Payment-ka
	// Booking-kaas la xiriira.
	payment, err := h.service.GetPaymentByBookingID(
		bookingID,
	)

	// Haddii Payment-ka la waayo ama Service-ku
	// error soo celiyo.
	if err != nil {

		// 404 Not Found
		//
		// Waxaa loo isticmaalaa marka Payment-ka
		// la raadinayo aan la helin.
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "payment not found",
			"error":   err.Error(),
		})

		return
	}

	// =================================================
	// SUCCESS RESPONSE
	// =================================================
	//
	// Payment-ka waa la helay.
	//
	// 200 = OK.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "payment loaded successfully",

		// Payment-ka la helay.
		"data": payment,
	})
}

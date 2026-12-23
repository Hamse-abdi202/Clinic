package services

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"clinic-system/models"
	"clinic-system/repository"
)

// =====================================================
// GST RATE
// =====================================================
//
// GST_RATE = 2.5%
//
// Tusaale:
// Subtotal = $100
//
// GST = 100 × 2.5 / 100
//     = $2.50
//
// =====================================================

const GST_RATE = 2.5

// =====================================================
// PAYMENT SERVICE INTERFACE
// =====================================================
//
// Interface-kan wuxuu qeexayaa shaqooyinka uu
// Payment Service qaban karo.
//
// Flow:
//
// Payment Handler
//       ↓
// Payment Service
//       ↓
// Payment Repository
//       ↓
// database/sql
//       ↓
// PostgreSQL
//
// Service-ku wuxuu qabtaa:
// 1. Validation
// 2. Data cleaning
// 3. Payment calculation
// 4. Business logic
// 5. Repository calls
//
// Service-ku MA qabto:
// ❌ Gin
// ❌ HTTP Response
// ❌ JSON Response
// ❌ SQL Query
//
// =====================================================

type PaymentService interface {

	// Samee payment cusub.
	CreatePayment(
		req *models.PaymentRequest,
	) (*models.Payment, error)

	// Soo qaado dhammaan payments.
	GetPayments() ([]models.Payment, error)

	// Soo qaado payment-ka booking gaar ah.
	GetPaymentByBookingID(
		bookingID int,
	) (*models.Payment, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// paymentService waa implementation-ka
// PaymentService interface.
//
// repository:
// Waa PaymentRepository-ka Service-ku isticmaalo
// si uu database-ka ula xiriiro.
//
// =====================================================

type paymentService struct {
	repository repository.PaymentRepository
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewPaymentService wuxuu abuuraa Payment Service.
//
// Repository ayaa constructor-ka lagu siinayaa.
// Tani waa Dependency Injection.
//
// Tusaale:
//
// paymentRepo := repository.NewPaymentRepository(db)
//
// paymentService := services.NewPaymentService(
//     paymentRepo,
// )
//
// =====================================================

func NewPaymentService(
	repository repository.PaymentRepository,
) PaymentService {

	return &paymentService{
		repository: repository,
	}
}

// =====================================================
// ROUND MONEY
// =====================================================
//
// Function-kan wuxuu lacagta ku wareejiyaa 2 decimal places.
//
// Tusaale:
//
// 10.456 → 10.46
// 10.453 → 10.45
//
// Waxaa muhiim u ah lacagaha si aysan
// floating-point calculation u keenin khaladaad badan.
//
// =====================================================

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

// =====================================================
// FORMAT MONEY
// =====================================================
//
// Function-kan lacagta wuxuu ka dhigayaa string leh
// 2 decimal places.
//
// Tusaale:
//
// 10     → "10.00"
// 10.5   → "10.50"
// 10.567 → "10.57"
//
// Waxaa badanaa loo isticmaalaa marka error message
// lacag lagu muujinayo.
//
// =====================================================

func formatMoney(value float64) string {
	return fmt.Sprintf("%.2f", value)
}

// =====================================================
// CREATE PAYMENT
// =====================================================
//
// Method-kan wuxuu sameynayaa payment.
//
// Shaqadiisu waa:
// 1. Hubinta request-ka
// 2. Nadiifinta input-ka
// 3. Validation
// 4. Xisaabinta subtotal
// 5. Xisaabinta GST
// 6. Xisaabinta final amount
// 7. Hubinta payment hore
// 8. Xisaabinta balance
// 9. Go'aaminta status
// 10. Create ama Update payment
//
// =====================================================

func (s *paymentService) CreatePayment(
	req *models.PaymentRequest,
) (*models.Payment, error) {

	// =================================================
	// NIL CHECK
	// =================================================
	//
	// Hubi in request-ku aanu nil ahayn.
	//
	// Haddii req == nil yahay,
	// xog payment ah lama soo dirin.
	//

	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	// =================================================
	// CLEAN INPUT
	// =================================================
	//
	// strings.TrimSpace() wuxuu ka saaraa spaces-ka
	// bilowga iyo dhammaadka text-ka.
	//
	// Tusaale:
	//
	// "  Cash  "
	//
	// wuxuu noqonayaa:
	//
	// "Cash"
	//
	// =================================================

	req.Method = strings.TrimSpace(req.Method)
	req.TransactionID = strings.TrimSpace(req.TransactionID)

	// =================================================
	// VALIDATION
	// =================================================

	// -------------------------------------------------
	// Booking ID waa inuu ka weyn yahay 0.
	// -------------------------------------------------

	if req.BookingID <= 0 {
		return nil, errors.New("booking_id is required")
	}

	// -------------------------------------------------
	// Amount waa inuu ka weyn yahay zero.
	//
	// Amount = qiimaha guud ee adeegga/booking-ka
	// ka hor discount iyo GST.
	// -------------------------------------------------

	if req.Amount <= 0 {
		return nil, errors.New("amount must be greater than zero")
	}

	// -------------------------------------------------
	// Discount ma noqon karo negative.
	// -------------------------------------------------

	if req.Discount < 0 {
		return nil, errors.New("discount cannot be negative")
	}

	// -------------------------------------------------
	// Discount kama weynaan karo Amount.
	//
	// Tusaale:
	//
	// Amount   = $100
	// Discount = $150 ❌
	//
	// Taasi ma saxna.
	// -------------------------------------------------

	if req.Discount > req.Amount {
		return nil, errors.New(
			"discount cannot be greater than amount",
		)
	}

	// -------------------------------------------------
	// Paid Amount waa inuu ka weyn yahay zero.
	// -------------------------------------------------

	if req.PaidAmount <= 0 {
		return nil, errors.New(
			"paid amount must be greater than zero",
		)
	}

	// -------------------------------------------------
	// Payment Method waa required.
	//
	// Tusaale:
	// Cash
	// Card
	// Mobile Money
	// -------------------------------------------------

	if req.Method == "" {
		return nil, errors.New(
			"payment method is required",
		)
	}

	// =================================================
	// ROUND
	// =================================================
	//
	// Lacagaha waxaan ku wareejinaynaa 2 decimal places.
	//
	// Tani waxay ka caawineysaa in calculations-ka
	// lacagta ay noqdaan kuwo isku mid ah.
	//

	amount := roundMoney(req.Amount)
	discount := roundMoney(req.Discount)
	paidAmount := roundMoney(req.PaidAmount)

	// =================================================
	// SUBTOTAL
	// =================================================
	//
	// Subtotal waxaa lagu xisaabinayaa:
	//
	// Amount - Discount
	//
	// Tusaale:
	//
	// Amount   = $100
	// Discount = $10
	//
	// Subtotal = $90
	//
	// =================================================

	subtotal := roundMoney(
		amount - discount,
	)

	// -------------------------------------------------
	// Subtotal waa inuu ka weyn yahay zero.
	// -------------------------------------------------

	if subtotal <= 0 {
		return nil, errors.New(
			"subtotal must be greater than zero",
		)
	}

	// =================================================
	// GST
	// =================================================
	//
	// GST waxaa laga xisaabinayaa subtotal-ka.
	//
	// Formula:
	//
	// GST = Subtotal × GST_RATE / 100
	//
	// Haddii:
	//
	// Subtotal = $100
	// GST_RATE = 2.5
	//
	// GST = $2.50
	//
	// =================================================

	gst := roundMoney(
		subtotal * GST_RATE / 100,
	)

	// =================================================
	// FINAL AMOUNT
	// =================================================
	//
	// Final Amount waa:
	//
	// Subtotal + GST
	//
	// Tusaale:
	//
	// Subtotal = $100
	// GST      = $2.50
	//
	// Final = $102.50
	//
	// =================================================

	finalAmount := roundMoney(
		subtotal + gst,
	)

	// =================================================
	// CHECK EXISTING PAYMENT
	// =================================================
	//
	// Marka hore waxaan hubineynaa haddii booking-kan
	// uu horey u lahaa payment.
	//
	// Haddii payment hore jiro, ma abuureyno payment
	// cusub; waxaan eegaynaa balance-ka oo aan update
	// gareyneynaa.
	//
	// =================================================

	oldPayment, err := s.repository.GetPaymentByBookingID(
		req.BookingID,
	)

	// =================================================
	// EXISTING PAYMENT FOUND
	// =================================================
	//
	// Haddii repository-ku payment hore soo helo,
	// oldPayment != nil ayuu noqonayaa.
	//
	// =================================================

	if err == nil && oldPayment != nil {

		// -------------------------------------------------
		// Soo qaado values-ka payment-ka hore,
		// kadibna ku wareeji 2 decimal.
		// -------------------------------------------------

		existingFinal := roundMoney(
			oldPayment.FinalAmount,
		)

		existingPaid := roundMoney(
			oldPayment.PaidAmount,
		)

		existingBalance := roundMoney(
			oldPayment.Balance,
		)

		// =============================================
		// ALREADY FULLY PAID
		// =============================================
		//
		// Haddii balance = 0
		// ama paid amount uu la mid yahay / ka weyn yahay
		// final amount,
		// payment-ku horey ayuu u dhammaaday.
		//
		// Sidaas darteed payment kale lama ogola.
		//

		if existingBalance <= 0 ||
			existingPaid >= existingFinal {

			return nil, errors.New(
				"payment is already fully paid",
			)
		}

		// =============================================
		// CHECK NEW PAYMENT AGAINST BALANCE
		// =============================================
		//
		// Payment cusub kama weynaan karo balance-ka
		// haray.
		//
		// Tusaale:
		//
		// Remaining Balance = $50
		// New Paid Amount   = $70 ❌
		//
		// Waxaa la diidayaa.
		//

		if paidAmount > existingBalance {

			return nil, fmt.Errorf(
				"paid amount cannot be greater than remaining balance: $%s",
				formatMoney(existingBalance),
			)
		}

		// =============================================
		// TOTAL PAID
		// =============================================
		//
		// Lacagtii hore + payment-ka cusub.
		//
		// Tusaale:
		//
		// Existing Paid = $60
		// New Paid      = $20
		//
		// New Paid Total = $80
		//

		newPaid := roundMoney(
			existingPaid + paidAmount,
		)

		// =============================================
		// BALANCE
		// =============================================
		//
		// Balance cusub:
		//
		// Final Amount - Total Paid
		//
		// Tusaale:
		//
		// Final Amount = $100
		// New Paid     = $80
		//
		// Balance = $20
		//

		balance := roundMoney(
			existingFinal - newPaid,
		)

		// -------------------------------------------------
		// Haddii balance uu negative noqdo,
		// 0 ayaan ka dhigaynaa.
		// -------------------------------------------------

		if balance < 0 {
			balance = 0
		}

		// =============================================
		// STATUS
		// =============================================
		//
		// Default ahaan payment-ku waa partial.
		//
		// Haddii balance > 0:
		//
		// status = partial
		//
		// Haddii balance <= 0:
		//
		// status = paid
		//
		// =============================================

		status := "partial"

		if balance <= 0 {
			status = "paid"
			balance = 0
		}

		// =============================================
		// UPDATE EXISTING PAYMENT
		// =============================================
		//
		// Ma sameyneyno payment cusub.
		//
		// Waxaan update gareyneynaa payment-kii hore:
		//
		// - Booking ID
		// - Total Paid
		// - Balance
		// - Payment Method
		// - Transaction ID
		// - Status
		//
		// =============================================

		return s.repository.UpdatePayment(
			req.BookingID,
			newPaid,
			balance,
			req.Method,
			req.TransactionID,
			status,
		)
	}

	// =================================================
	// NO EXISTING PAYMENT
	// =================================================
	//
	// Haddii payment hore uusan jirin,
	// waxaan sameyneynaa payment cusub.
	//
	// =================================================

	// -------------------------------------------------
	// Important:
	//
	// Paid Amount kama weynaan karo Final Amount.
	//
	// Tusaale:
	//
	// Final Amount = $100
	// Paid Amount  = $150 ❌
	//
	// -------------------------------------------------

	if paidAmount > finalAmount {

		return nil, fmt.Errorf(
			"paid amount cannot be greater than final amount: $%s",
			formatMoney(finalAmount),
		)
	}

	// =================================================
	// BALANCE
	// =================================================
	//
	// Balance = Final Amount - Paid Amount
	//
	// Tusaale:
	//
	// Final Amount = $100
	// Paid Amount  = $60
	//
	// Balance = $40
	//
	// =================================================

	balance := roundMoney(
		finalAmount - paidAmount,
	)

	// -------------------------------------------------
	// Balance negative ma noqon karo.
	// -------------------------------------------------

	if balance < 0 {
		balance = 0
	}

	// =================================================
	// STATUS
	// =================================================
	//
	// Haddii balance jiro:
	//
	// partial
	//
	// Haddii balance = 0:
	//
	// paid
	//
	// =================================================

	status := "partial"

	if balance <= 0 {
		status = "paid"
		balance = 0
	}

	// =================================================
	// CREATE
	// =================================================
	//
	// Hadda payment-ka cusub waxaa loo dirayaa
	// Payment Repository.
	//
	// Waxaa loo gudbinayaa:
	//
	// req
	// gst
	// finalAmount
	// balance
	// status
	//
	// Repository ayaa database-ka ku kaydinaya.
	//
	// =================================================

	return s.repository.CreatePayment(
		req,
		gst,
		finalAmount,
		balance,
		status,
	)
}

// =====================================================
// GET ALL PAYMENTS
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa dhammaan payments.
//
// Service-ku wuxuu si toos ah ugu yeerayaa Repository.
//
// =====================================================

func (s *paymentService) GetPayments() (
	[]models.Payment,
	error,
) {

	// Repository ayaa database-ka ka soo qaadaya
	// dhammaan payments-ka.

	return s.repository.GetPayments()
}

// =====================================================
// GET PAYMENT BY BOOKING
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa payment-ka
// booking gaar ah.
//
// Tusaale:
//
// bookingID = 10
//
// Waxaa la raadinayaa payment-ka booking 10.
//
// =====================================================

func (s *paymentService) GetPaymentByBookingID(
	bookingID int,
) (*models.Payment, error) {

	// -------------------------------------------------
	// Hubi Booking ID.
	//
	// Waa inuu ka weyn yahay 0.
	// -------------------------------------------------

	if bookingID <= 0 {
		return nil, errors.New(
			"invalid booking id",
		)
	}

	// -------------------------------------------------
	// Haddii ID-gu sax yahay,
	// Repository ayaa database-ka ka raadinaya.
	// -------------------------------------------------

	return s.repository.GetPaymentByBookingID(
		bookingID,
	)
}

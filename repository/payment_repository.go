package repository

import (
	"clinic-system/models"
	"database/sql"
	"errors"
)

// =====================================================
// PAYMENT REPOSITORY
// =====================================================
//
// Payment Repository wuxuu mas'uul ka yahay
// database operations-ka Payment.
//
// Shaqooyinka uu qabanayo:
//
// 1. Create Payment
// 2. Update Existing Payment
// 3. Get All Payments
// 4. Get Payment By Booking ID
//
// Repository-ku wuxuu si toos ah ula shaqeeyaa:
//
// database/sql
//       ↓
// PostgreSQL
//
// Repository-ku MA qabto:
//
// ❌ Gin
// ❌ HTTP
// ❌ JSON
// ❌ HTTP Status Code
//
// Business logic-ka sida:
//
// - GST calculation
// - Discount
// - Final amount
// - Balance
// - Payment status
//
// waxaa sameeya Service.
//
// Repository-ku wuxuu qaataa values-ka Service-ku
// xisaabiyay kadibna database ayuu ku kaydiyaa.
//
// Flow:
//
// Client
//    ↓
// PaymentHandler
//    ↓
// PaymentService
//    ↓
// PaymentRepository
//    ↓
// database/sql
//    ↓
// PostgreSQL
//
// =====================================================

// =====================================================
// PAYMENT REPOSITORY INTERFACE
// =====================================================
//
// Interface-kan wuxuu qeexayaa methods-ka
// Payment Repository uu leeyahay.
//
// Service-ku wuxuu isticmaalaa interface-kan.
//
// Waxaa jira 4 operations:
//
// 1. CreatePayment
// 2. UpdatePayment
// 3. GetPayments
// 4. GetPaymentByBookingID
//
// =====================================================

type PaymentRepository interface {

	// -------------------------------------------------
	// CREATE FIRST PAYMENT
	// -------------------------------------------------
	//
	// Payment-ka ugu horreeya ee booking-ka ayaa
	// database-ka lagu kaydinayaa.
	//
	// gst:
	// GST amount-ka Service-ku xisaabiyay.
	//
	// finalAmount:
	// Amount-ka ugu dambeeya kadib discount + GST.
	//
	// balance:
	// Lacagta weli ka dhiman.
	//
	// status:
	// Tusaale:
	// partial
	// paid
	CreatePayment(
		req *models.PaymentRequest,
		gst float64,
		finalAmount float64,
		balance float64,
		status string,
	) (*models.Payment, error)

	// -------------------------------------------------
	// UPDATE EXISTING PAYMENT
	// -------------------------------------------------
	//
	// Waxaa loo isticmaalaa marka booking hore
	// payment ugu jiray oo lacag kale lagu darayo.
	UpdatePayment(
		bookingID int,
		paidAmount float64,
		balance float64,
		method string,
		transactionID string,
		status string,
	) (*models.Payment, error)

	// -------------------------------------------------
	// GET ALL PAYMENTS
	// -------------------------------------------------
	//
	// Dhammaan payments-ka database-ka ayuu
	// kasoo qaadanayaa.
	GetPayments() ([]models.Payment, error)

	// -------------------------------------------------
	// GET PAYMENT BY BOOKING
	// -------------------------------------------------
	//
	// Payment-ka booking gaar ah ayuu
	// database-ka kasoo qaadanayaa.
	GetPaymentByBookingID(
		bookingID int,
	) (*models.Payment, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// paymentRepository waa implementation-ka dhabta ah
// ee PaymentRepository interface.
//
// db *sql.DB:
// Waa database connection-ka PostgreSQL.
//
// =====================================================

type paymentRepository struct {

	// db wuxuu hayaa database connection-ka.
	db *sql.DB
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewPaymentRepository wuxuu abuuraa
// paymentRepository.
//
// Waxaa loo soo diraa:
//
// db *sql.DB
//
// Kadib db-ga waxaa lagu kaydinayaa repository-ga.
//
// Flow:
//
// Database Connection
//       ↓
// NewPaymentRepository(db)
//       ↓
// paymentRepository
//       ↓
// PaymentService
//
// =====================================================

func NewPaymentRepository(
	db *sql.DB,
) PaymentRepository {

	return &paymentRepository{
		db: db,
	}
}

// =====================================================
// CREATE PAYMENT
// =====================================================
//
// Method-kan wuxuu sameynayaa payment cusub.
//
// SQL operation:
//
// INSERT
//
// Table:
//
// payments
//
// Waxaa la kaydinayaa:
//
// - booking_id
// - amount
// - discount
// - gst
// - final_amount
// - paid_amount
// - remaining
// - payment_method
// - transaction_id
// - status
//
// RETURNING:
// PostgreSQL wuxuu soo celinayaa payment-ka
// cusub kadib INSERT.
//
// =====================================================

func (r *paymentRepository) CreatePayment(
	req *models.PaymentRequest,
	gst float64,
	finalAmount float64,
	balance float64,
	status string,
) (*models.Payment, error) {

	// Object cusub oo lagu kaydinayo
	// payment-ka database-ka kasoo noqda.
	var payment models.Payment

	// QueryRow:
	// Waxaa loo isticmaalaa INSERT-ka kadibna
	// RETURNING wuxuu soo celinayaa hal result.
	err := r.db.QueryRow(`
		INSERT INTO payments (
			booking_id,
			amount,
			discount,
			gst,
			final_amount,
			paid_amount,
			remaining,
			payment_method,
			transaction_id,
			status
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9,
			$10
		)
		RETURNING
			id,
			booking_id,
			amount,
			discount,
			gst,
			final_amount,
			paid_amount,
			remaining,
			payment_method,
			transaction_id,
			status,
			created_at
	`,
		// $1 = Booking ID
		req.BookingID,

		// $2 = Original amount
		req.Amount,

		// $3 = Discount
		req.Discount,

		// $4 = GST
		gst,

		// $5 = Final amount
		finalAmount,

		// $6 = Amount paid
		req.PaidAmount,

		// $7 = Remaining balance
		balance,

		// $8 = Payment method
		req.Method,

		// $9 = Transaction ID
		req.TransactionID,

		// $10 = Payment status
		status,
	).Scan(
		// Database values → Payment model
		&payment.ID,
		&payment.BookingID,
		&payment.Amount,
		&payment.Discount,
		&payment.GST,
		&payment.FinalAmount,
		&payment.PaidAmount,
		&payment.Balance,
		&payment.PaymentMethod,
		&payment.TxRef,
		&payment.Status,
		&payment.CreatedAt,
	)

	// Haddii INSERT ama Scan error dhaco.
	if err != nil {
		return nil, err
	}

	// Payment-ka cusub ayaa Service-ka loo celinayaa.
	return &payment, nil
}

// =====================================================
// UPDATE EXISTING PAYMENT
// =====================================================
//
// Method-kan wuxuu cusbooneysiinayaa payment
// hore ugu jiray database-ka.
//
// Tusaale:
//
// Final Amount = $100
// Paid         = $40
// Balance      = $60
//
// Haddii patient-ku bixiyo $60 kale:
//
// Paid         = $100
// Balance      = $0
// Status       = paid
//
// Service-ka ayaa xisaabinta sameeya.
// Repository-kan wuxuu kaliya UPDATE sameynayaa.
//
// =====================================================

func (r *paymentRepository) UpdatePayment(
	bookingID int,
	paidAmount float64,
	balance float64,
	method string,
	transactionID string,
	status string,
) (*models.Payment, error) {

	// Object lagu kaydinayo payment-ka
	// updated-ka ah.
	var payment models.Payment

	// UPDATE query.
	//
	// WHERE booking_id = $6
	//
	// Taas macnaheedu waa payment-ka
	// booking-kaas ayaa la update-gareynayaa.
	err := r.db.QueryRow(`
		UPDATE payments
		SET
			paid_amount = $1,
			remaining = $2,
			payment_method = $3,
			transaction_id = $4,
			status = $5
		WHERE booking_id = $6
		RETURNING
			id,
			booking_id,
			amount,
			discount,
			gst,
			final_amount,
			paid_amount,
			remaining,
			payment_method,
			transaction_id,
			status,
			created_at
	`,
		// $1 = total paid amount
		paidAmount,

		// $2 = remaining balance
		balance,

		// $3 = payment method
		method,

		// $4 = transaction ID
		transactionID,

		// $5 = payment status
		status,

		// $6 = booking ID
		bookingID,
	).Scan(
		// Database result → Payment model
		&payment.ID,
		&payment.BookingID,
		&payment.Amount,
		&payment.Discount,
		&payment.GST,
		&payment.FinalAmount,
		&payment.PaidAmount,
		&payment.Balance,
		&payment.PaymentMethod,
		&payment.TxRef,
		&payment.Status,
		&payment.CreatedAt,
	)

	// Haddii UPDATE ama Scan error dhaco.
	if err != nil {

		// sql.ErrNoRows:
		// Payment-ka booking-kan lama helin.
		if errors.Is(err, sql.ErrNoRows) {

			return nil, errors.New(
				"payment not found",
			)
		}

		// Database error kale.
		return nil, err
	}

	// Payment-ka updated ayaa la celinayaa.
	return &payment, nil
}

// =====================================================
// GET ALL PAYMENTS
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa
// dhammaan payments-ka.
//
// Halkan waxaa la isticmaalayaa:
//
// INNER JOIN bookings
//
// Sababta:
// Payment-ka waxaa lala rabaa xogta patient-ka
// ee booking-ka.
//
// Relationship:
//
// payments.booking_id
//        ↓
// bookings.id
//
// Waxaa laga soo qaadayaa:
//
// - Payment information
// - Patient name
// - Patient phone
//
// =====================================================

func (r *paymentRepository) GetPayments() (
	[]models.Payment,
	error,
) {

	// SQL query.
	//
	// p = payments
	// b = bookings
	//
	// INNER JOIN:
	// Payment kasta waa inuu leeyahay booking
	// la xiriira.
	rows, err := r.db.Query(`
		SELECT
			p.id,
			p.booking_id,
			b.patient_name,
			b.patient_phone,
			p.amount,
			p.discount,
			p.gst,
			p.final_amount,
			p.paid_amount,
			p.remaining,
			p.payment_method,
			p.transaction_id,
			p.status,
			p.created_at
		FROM payments p
		INNER JOIN bookings b
			ON p.booking_id = b.id
		ORDER BY p.id DESC
	`)

	// Haddii query-gu fashilmo.
	if err != nil {
		return nil, err
	}

	// Rows-ka waa la xirayaa marka function-ku
	// dhamaado.
	defer rows.Close()

	// Slice loogu talagalay payments-ka.
	payments := make(
		[]models.Payment,
		0,
	)

	// Row kasta ayaa la akhrinayaa.
	for rows.Next() {

		// Payment object cusub.
		var payment models.Payment

		// Database row → Payment model.
		err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.PatientName,
			&payment.Phone,
			&payment.Amount,
			&payment.Discount,
			&payment.GST,
			&payment.FinalAmount,
			&payment.PaidAmount,
			&payment.Balance,
			&payment.PaymentMethod,
			&payment.TxRef,
			&payment.Status,
			&payment.CreatedAt,
		)

		// Haddii Scan error dhaco.
		if err != nil {
			return nil, err
		}

		// Payment-ka lagu darayo slice-ka.
		payments = append(
			payments,
			payment,
		)
	}

	// Hubinta haddii error dhacay inta
	// rows-ka la dhex socday.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Dhammaan payments-ka ayaa la celinayaa.
	return payments, nil
}

// =====================================================
// GET PAYMENT BY BOOKING ID
// =====================================================
//
// Method-kan wuxuu soo qaadayaa payment-ka
// booking gaar ah.
//
// Tusaale:
//
// bookingID = 15
//
// SQL:
//
// WHERE p.booking_id = 15
//
// LIMIT 1:
//
// Hal payment oo keliya ayaa la soo celinayaa.
//
// ORDER BY p.id DESC:
//
// Haddii ay jiraan records badan,
// kan ID-giisu ugu dambeeyay ayaa marka hore
// la dooranayaa.
//
// =====================================================

func (r *paymentRepository) GetPaymentByBookingID(
	bookingID int,
) (*models.Payment, error) {

	// Object lagu kaydinayo payment-ka.
	var payment models.Payment

	// QueryRow:
	// Hal payment ayaa la filayaa.
	//
	// INNER JOIN bookings:
	// Waxaa sidoo kale la keenayaa
	// patient_name iyo patient_phone.
	err := r.db.QueryRow(`
		SELECT
			p.id,
			p.booking_id,
			b.patient_name,
			b.patient_phone,
			p.amount,
			p.discount,
			p.gst,
			p.final_amount,
			p.paid_amount,
			p.remaining,
			p.payment_method,
			p.transaction_id,
			p.status,
			p.created_at
		FROM payments p
		INNER JOIN bookings b
			ON p.booking_id = b.id
		WHERE p.booking_id = $1
		ORDER BY p.id DESC
		LIMIT 1
	`,
		// $1 = Booking ID
		bookingID,
	).Scan(
		// Database → Payment model
		&payment.ID,
		&payment.BookingID,
		&payment.PatientName,
		&payment.Phone,
		&payment.Amount,
		&payment.Discount,
		&payment.GST,
		&payment.FinalAmount,
		&payment.PaidAmount,
		&payment.Balance,
		&payment.PaymentMethod,
		&payment.TxRef,
		&payment.Status,
		&payment.CreatedAt,
	)

	// Haddii query-gu error keeno.
	if err != nil {

		// Haddii payment-ka booking-kan uusan jirin.
		if errors.Is(err, sql.ErrNoRows) {

			return nil, errors.New(
				"payment not found",
			)
		}

		// Database error kale.
		return nil, err
	}

	// Payment-ka la helay ayaa Service-ka loo celinayaa.
	return &payment, nil
}

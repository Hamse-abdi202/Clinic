package models

import "time"

// =====================================================
// PAYMENT
// =====================================================

type Payment struct {
	ID            int       `json:"id"`
	BookingID     int       `json:"booking_id"`
	PatientName   string    `json:"patient_name"`
	Phone         string    `json:"phone"`
	Amount        float64   `json:"amount"`
	Discount      float64   `json:"discount"`
	GST           float64   `json:"gst"`
	FinalAmount   float64   `json:"final_amount"`
	PaidAmount    float64   `json:"paid_amount"`
	Balance       float64   `json:"balance"`
	PaymentMethod string    `json:"payment_method"`
	TxRef         string    `json:"tx_ref"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// =====================================================
// CREATE PAYMENT REQUEST
// =====================================================

type PaymentRequest struct {
	BookingID     int     `json:"booking_id"`
	Amount        float64 `json:"amount"`
	Discount      float64 `json:"discount"`
	PaidAmount    float64 `json:"paid_amount"`
	Method        string  `json:"method"`
	TransactionID string  `json:"transaction_id"`
}

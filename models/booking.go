package models

import "time"

// =====================================================
// BOOKING
// =====================================================

type Booking struct {
	ID              int       `json:"id"`
	PatientID       int       `json:"patient_id,omitempty"`
	DoctorID        int       `json:"doctor_id"`
	PatientName     string    `json:"patient_name"`
	PatientPhone    string    `json:"patient_phone"`
	AppointmentTime time.Time `json:"appointment_time"`
	Reason          string    `json:"reason"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

// =====================================================
// CREATE BOOKING
// =====================================================

type CreateBookingRequest struct {
	DoctorID        int    `json:"doctor_id" binding:"required"`
	PatientName     string `json:"patient_name" binding:"required"`
	PatientPhone    string `json:"patient_phone" binding:"required"`
	AppointmentTime string `json:"appointment_time" binding:"required"`
	Reason          string `json:"reason"`
}

// =====================================================
// UPDATE BOOKING
// =====================================================

type UpdateBookingRequest struct {
	ID              int    `json:"id"`
	DoctorID        int    `json:"doctor_id" binding:"required"`
	PatientName     string `json:"patient_name" binding:"required"`
	PatientPhone    string `json:"patient_phone" binding:"required"`
	AppointmentTime string `json:"appointment_time" binding:"required"`
	Reason          string `json:"reason"`
	Status          string `json:"status"`
}

// =====================================================
// STATUS
// =====================================================

type UpdateBookingStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// =====================================================
// RESPONSE
// =====================================================

type BookingResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    []Booking `json:"data,omitempty"`
}

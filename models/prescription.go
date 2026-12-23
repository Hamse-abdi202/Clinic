package models

import "time"

// =====================================================
// PRESCRIPTION REQUEST
// =====================================================

type PrescriptionRequest struct {
	BookingID   int                    `json:"booking_id"`
	DoctorID    int                    `json:"doctor_id"`
	Diagnosis   string                 `json:"diagnosis"`
	Medications []PrescriptionMedicine `json:"medications"`
}

// =====================================================
// PRESCRIPTION MEDICINE REQUEST
// =====================================================

type PrescriptionMedicine struct {
	MedicationID int    `json:"medication_id"`
	Dosage       string `json:"dosage"`
	Instructions string `json:"instructions"`
	Quantity     int    `json:"quantity"`
}

// =====================================================
// PRESCRIPTION
// =====================================================

type Prescription struct {
	ID           int       `json:"id"`
	BookingID    int       `json:"booking_id"`
	DoctorID     int       `json:"doctor_id"`
	PatientName  string    `json:"patient_name"`
	PatientPhone string    `json:"patient_phone"`
	MedicationID int       `json:"medication_id"`
	Diagnosis    string    `json:"diagnosis"`
	Dosage       string    `json:"dosage"`
	Instructions string    `json:"instructions"`
	Quantity     int       `json:"quantity"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// =====================================================
// BOOKING DATA FOR PRESCRIPTION
// =====================================================

type BookingPrescriptionData struct {
	PatientName  string `json:"patient_name"`
	PatientPhone string `json:"patient_phone"`
	DoctorID     int    `json:"doctor_id"`
	Status       string `json:"status"`
}

// =====================================================
// CREATE PRESCRIPTION RESPONSE
// =====================================================

type PrescriptionCreatedResponse struct {
	BookingID       int    `json:"booking_id"`
	DoctorID        int    `json:"doctor_id"`
	PatientName     string `json:"patient_name"`
	PatientPhone    string `json:"patient_phone"`
	PrescriptionIDs []int  `json:"prescription_ids"`
}

// =====================================================
// DISPENSE REQUEST
// =====================================================

type DispensePrescriptionsRequest struct {
	PrescriptionIDs []int  `json:"prescription_ids"`
	DispensedBy     string `json:"dispensed_by"`
}

// =====================================================
// DISPENSED MEDICINE
// =====================================================

type DispensedMedicine struct {
	PrescriptionID int     `json:"prescription_id"`
	BookingID      int     `json:"booking_id"`
	DoctorID       int     `json:"doctor_id"`
	PatientName    string  `json:"patient_name"`
	PatientPhone   string  `json:"patient_phone"`
	MedicationID   int     `json:"medication_id"`
	Medicine       string  `json:"medicine"`
	Dosage         string  `json:"dosage"`
	Quantity       int     `json:"quantity"`
	UnitPrice      float64 `json:"unit_price"`
	TotalPrice     float64 `json:"total_price"`
	Status         string  `json:"status"`
	DispensedBy    string  `json:"dispensed_by"`
}

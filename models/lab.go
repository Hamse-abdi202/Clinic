package models

// =====================================================
// LAB REQUEST
// =====================================================

type LabRequest struct {
	ID           int    `json:"id"`
	BookingID    int    `json:"booking_id"`
	DoctorName   string `json:"doctor_name"`
	PatientName  string `json:"patient_name"`
	PatientPhone string `json:"patient_phone"`
	TestName     string `json:"test_name"`
	Status       string `json:"status"`
}

// =====================================================
// CREATE LAB REQUEST
// =====================================================

type CreateLabRequest struct {
	BookingID    int    `json:"booking_id" binding:"required"`
	DoctorName   string `json:"doctor_name"`
	PatientName  string `json:"patient_name" binding:"required"`
	PatientPhone string `json:"patient_phone"`
	TestName     string `json:"test_name" binding:"required"`
}

// =====================================================
// ADD LAB RESULT REQUEST
// =====================================================

type AddLabResultRequest struct {
	LabRequestID int    `json:"lab_request_id" binding:"required"`
	Result       string `json:"result" binding:"required"`
}

// =====================================================
// LAB RESULT
// =====================================================

type LabResult struct {
	ID           int    `json:"id"`
	LabRequestID int    `json:"lab_request_id"`
	BookingID    int    `json:"booking_id"`
	PatientName  string `json:"patient_name"`
	PatientPhone string `json:"patient_phone"`
	TestName     string `json:"test_name"`
	DoctorName   string `json:"doctor_name"`
	Result       string `json:"result"`
	Status       string `json:"status"`
}

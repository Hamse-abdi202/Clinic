package models

// =====================================================
// DISPENSE REQUEST
// =====================================================

type DispenseRequest struct {
	PrescriptionID int    `json:"prescription_id"`
	DispensedBy    string `json:"dispensed_by"`
}

// =====================================================
// DISPENSE DATA
// =====================================================
//
// Service → Repository
//
// Data-kan repository-ku wuxuu u isticmaalaa
// database transaction-ka.
//

type DispenseData struct {
	PrescriptionID int
	MedicationID   int
	Quantity       int
	DispensedBy    string
}

// =====================================================
// PRESCRIPTION FOR DISPENSE
// =====================================================

type PrescriptionForDispense struct {
	MedicationID int    `json:"medication_id"`
	Quantity     int    `json:"quantity"`
	Status       string `json:"status"`
}

// =====================================================
// MEDICATION FOR DISPENSE
// =====================================================

type MedicationForDispense struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Stock int     `json:"stock"`
	Price float64 `json:"price"`
}

// =====================================================
// PHARMACY DISPENSE
// =====================================================

type PharmacyDispense struct {
	ID             int     `json:"id"`
	PrescriptionID int     `json:"prescription_id"`
	MedicationID   int     `json:"medication_id"`
	Medication     string  `json:"medication"`
	Quantity       int     `json:"quantity"`
	UnitPrice      float64 `json:"unit_price"`
	TotalPrice     float64 `json:"total_price"`
	DispensedBy    string  `json:"dispensed_by"`
	CreatedAt      string  `json:"created_at"`
}

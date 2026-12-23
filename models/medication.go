package models

// =====================================================
// MEDICATION
// =====================================================

type Medication struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Dosage   string  `json:"dosage"`
	Stock    int     `json:"stock"`
	Price    float64 `json:"price"`
}

// =====================================================
// CREATE MEDICATION REQUEST
// =====================================================

type CreateMedicationRequest struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Dosage   string  `json:"dosage"`
	Stock    int     `json:"stock"`
	Price    float64 `json:"price"`
}

// =====================================================
// UPDATE MEDICATION REQUEST
// =====================================================

type UpdateMedicationRequest struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Dosage   string  `json:"dosage"`
	Stock    int     `json:"stock"`
	Price    float64 `json:"price"`
}

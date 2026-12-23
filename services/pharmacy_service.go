package services

import (
	"errors"
	"strings"

	"clinic-system/models"
	"clinic-system/repository"
)

// =====================================================
// PHARMACY SERVICE INTERFACE
// =====================================================
//
// Interface-kan wuxuu qeexayaa shaqooyinka uu
// Pharmacy Service qaban karo.
//
// Flow:
//
// Pharmacy Handler
//       ↓
// Pharmacy Service
//       ↓
// Pharmacy Repository
//       ↓
// database/sql
//       ↓
// PostgreSQL
//
// Service-ku wuxuu qabtaa:
// 1. Validation
// 2. Business logic
// 3. Hubinta prescription
// 4. Hubinta medicine
// 5. Hubinta stock
// 6. Xisaabinta lacagta
// 7. Repository calls
//
// Service-ku MA qabto:
// ❌ Gin
// ❌ HTTP Response
// ❌ JSON Response
// ❌ SQL Query
//
// =====================================================

type PharmacyService interface {

	// Daawo ka bixi prescription.
	DispenseMedicine(
		prescriptionID int,
		dispensedBy string,
	) (map[string]interface{}, error)

	// Soo qaado dhammaan daawooyinka la bixiyay.
	GetDispenses() (
		[]models.PharmacyDispense,
		error,
	)

	// Soo qaado dispense gaar ah iyadoo ID la isticmaalayo.
	GetDispenseByID(
		id int,
	) (*models.PharmacyDispense, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// pharmacyService waa implementation-ka
// PharmacyService interface.
//
// repository:
// Waa PharmacyRepository-ka Service-ku isticmaalo
// si uu ula xiriiro database-ka.
//
// =====================================================

type pharmacyService struct {
	repository repository.PharmacyRepository
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewPharmacyService wuxuu abuuraa Pharmacy Service.
//
// Repository ayaa constructor-ka lagu siinayaa.
// Tani waa Dependency Injection.
//
// Tusaale:
//
// pharmacyRepo := repository.NewPharmacyRepository(db)
//
// pharmacyService := services.NewPharmacyService(
//     pharmacyRepo,
// )
//
// =====================================================

func NewPharmacyService(
	repo repository.PharmacyRepository,
) PharmacyService {

	return &pharmacyService{
		repository: repo,
	}
}

// =====================================================
// DISPENSE MEDICINE
// =====================================================
//
// Method-kan wuxuu pharmacy-ga ka fulinayaa
// bixinta daawo ku jirta prescription.
//
// Flow:
//
// Pharmacy
//    ↓
// Prescription Number
//    ↓
// Handler
//    ↓
// Service
//    ↓
// Repository
//    ↓
// Find Prescription
//    ↓
// Find Medicine
//    ↓
// Check Stock
//    ↓
// Calculate Total
//    ↓
// Remove Stock
//    ↓
// Save Pharmacy History
//    ↓
// Status = dispensed
//    ↓
// Return Receipt
//
// =====================================================

func (s *pharmacyService) DispenseMedicine(
	prescriptionID int,
	dispensedBy string,
) (map[string]interface{}, error) {

	// =================================================
	// 1. VALIDATE PRESCRIPTION ID
	// =================================================
	//
	// Prescription ID waa inuu ka weyn yahay 0.
	//
	// Tusaale:
	//
	// prescriptionID = 0  ❌
	// prescriptionID = -2 ❌
	// prescriptionID = 5  ✅
	//
	// Haddii ID-gu khaldan yahay,
	// service-ku ma sii wado process-ka.
	//

	if prescriptionID <= 0 {
		return nil, errors.New(
			"prescription id is required",
		)
	}

	// =================================================
	// 2. VALIDATE DISPENSED BY
	// =================================================
	//
	// dispensedBy wuxuu sheegayaa qofka daawada bixiyay.
	//
	// Tusaale:
	//
	// "Ahmed"
	// "Pharmacist"
	//
	// TrimSpace wuxuu ka saaraa spaces-ka
	// bilowga iyo dhammaadka.
	//

	dispensedBy = strings.TrimSpace(dispensedBy)

	// -------------------------------------------------
	// Haddii qofka bixiyay aan la sheegin,
	// default ahaan waxaan isticmaaleynaa "pharmacist".
	// -------------------------------------------------

	if dispensedBy == "" {
		dispensedBy = "pharmacist"
	}

	// =================================================
	// 3. GET PRESCRIPTION
	// =================================================
	//
	// Hadda waxaan repository-ka ka codsaneynaa
	// prescription-ka la rabo in la dispense gareeyo.
	//
	// Repository ayaa database-ka ka raadinaya.
	//

	prescription, err :=
		s.repository.GetPrescriptionForDispense(
			prescriptionID,
		)

	// -------------------------------------------------
	// Haddii prescription-ka la waayo ama database-ku
	// error bixiyo, process-ka waa la joojinayaa.
	// -------------------------------------------------

	if err != nil {
		return nil, err
	}

	// =================================================
	// 4. CHECK PRESCRIPTION STATUS
	// =================================================
	//
	// Waxaan hubineynaa status-ka prescription-ka.
	//
	// strings.TrimSpace() → spaces-ka ayuu saaraa.
	//
	// strings.ToLower() → wuxuu ka dhigaa lowercase.
	//
	// Tusaale:
	//
	// " DISPENSED "
	//
	// wuxuu noqonayaa:
	//
	// "dispensed"
	//
	// =================================================

	status := strings.ToLower(
		strings.TrimSpace(prescription.Status),
	)

	// -------------------------------------------------
	// Haddii prescription-kan horey loo dispense
	// gareeyay, mar labaad lama dispense gareyn karo.
	//
	// Tani waxay ka hortagaysaa in daawo laba jeer
	// laga bixiyo hal prescription.
	// -------------------------------------------------

	if status == "dispensed" {
		return nil, errors.New(
			"medicine already dispensed",
		)
	}

	// =================================================
	// 5. CHECK QUANTITY
	// =================================================
	//
	// Quantity waa tirada daawada bukaanka loo qoray.
	//
	// Waa inay ka weyn tahay 0.
	//
	// Tusaale:
	//
	// Quantity = 0  ❌
	// Quantity = -1 ❌
	// Quantity = 5  ✅
	//
	// =================================================

	if prescription.Quantity <= 0 {
		return nil, errors.New(
			"invalid prescription quantity",
		)
	}

	// =================================================
	// 6. GET MEDICATION
	// =================================================
	//
	// Prescription-ku wuxuu leeyahay MedicationID.
	//
	// Waxaan hadda repository-ka ka raadinaynaa
	// medication-kaas.
	//
	// Tusaale:
	//
	// Prescription:
	// MedicationID = 10
	//
	// Repository:
	// → raadi medication ID 10
	//
	// =================================================

	medication, err :=
		s.repository.GetMedicationForDispense(
			prescription.MedicationID,
		)

	// -------------------------------------------------
	// Haddii medication-ka la waayo,
	// process-ka waa la joojinayaa.
	// -------------------------------------------------

	if err != nil {
		return nil, err
	}

	// =================================================
	// 7. CHECK STOCK
	// =================================================
	//
	// Halkan waxaan hubineynaa in stock-ku ku filan yahay
	// quantity-ga prescription-ka.
	//
	// Tusaale:
	//
	// Stock    = 10
	// Quantity = 5
	//
	// 10 >= 5 → waa la dispense gareyn karaa ✅
	//
	// Laakiin:
	//
	// Stock    = 3
	// Quantity = 5
	//
	// 3 < 5 → stock kuma filna ❌
	//
	// =================================================

	if medication.Stock < prescription.Quantity {
		return nil, errors.New(
			"not enough medicine stock",
		)
	}

	// =================================================
	// 8. CALCULATE TOTAL
	// =================================================
	//
	// Total Price waxaa lagu xisaabinayaa:
	//
	// Unit Price × Quantity
	//
	// Tusaale:
	//
	// Medication Price = $5
	// Quantity         = 4
	//
	// Total Price = $5 × 4
	//             = $20
	//
	// =================================================

	totalPrice :=
		medication.Price *
			float64(prescription.Quantity)

	// =================================================
	// 9. DISPENSE
	// =================================================
	//
	// Hadda dhammaan validation-kii waa sax:
	//
	// ✅ Prescription ID sax
	// ✅ Prescription waa jiraa
	// ✅ Weli lama dispense gareyn
	// ✅ Quantity sax
	// ✅ Medication waa jiraa
	// ✅ Stock waa ku filan yahay
	//
	// Sidaas darteed waxaan Repository u diraynaa
	// DispenseData.
	//
	// Repository ayaa fulinaya database operations-ka,
	// sida:
	//
	// - Stock-ka dhimista
	// - Pharmacy history kaydinta
	// - Prescription status update
	//
	// =================================================

	err = s.repository.DispenseMedication(
		models.DispenseData{
			PrescriptionID: prescriptionID,
			MedicationID:   prescription.MedicationID,
			Quantity:       prescription.Quantity,
			DispensedBy:    dispensedBy,
		},
	)

	// -------------------------------------------------
	// Haddii dispense operation-ku error bixiyo,
	// process-ka waa la joojinayaa.
	// -------------------------------------------------

	if err != nil {
		return nil, err
	}

	// =================================================
	// 10. RETURN RECEIPT
	// =================================================
	//
	// Haddii dispense-ku guuleysto,
	// waxaan soo celinaynaa xogta receipt-ka.
	//
	// map[string]interface{} waxaa loo isticmaalay
	// in lagu soo celiyo fields kala duwan.
	//
	// Receipt-ku wuxuu leeyahay:
	//
	// - Prescription ID
	// - Medication ID
	// - Medication Name
	// - Quantity
	// - Unit Price
	// - Total Price
	// - Qofkii dispense gareeyay
	// - Status
	//
	// =================================================

	return map[string]interface{}{
		"prescription_id": prescriptionID,
		"medication_id":   medication.ID,
		"medication":      medication.Name,
		"quantity":        prescription.Quantity,
		"unit_price":      medication.Price,
		"total_price":     totalPrice,
		"dispensed_by":    dispensedBy,
		"status":          "dispensed",
	}, nil
}

// =====================================================
// GET ALL DISPENSES
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa dhammaan
// daawooyinka pharmacy-ga laga dispense gareeyay.
//
// Service-ku halkan wuxuu si toos ah ugu yeerayaa
// Repository.
//
// =====================================================

func (s *pharmacyService) GetDispenses() (
	[]models.PharmacyDispense,
	error,
) {

	// Repository ayaa database-ka ka soo qaadaya
	// dhammaan pharmacy dispense records-ka.

	return s.repository.GetDispenses()
}

// =====================================================
// GET DISPENSE BY ID
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa dispense record
// gaar ah iyadoo ID la isticmaalayo.
//
// Tusaale:
//
// GET /dispenses/5
//
// id = 5
//
// =====================================================

func (s *pharmacyService) GetDispenseByID(
	id int,
) (*models.PharmacyDispense, error) {

	// -------------------------------------------------
	// Hubi in ID-gu sax yahay.
	//
	// ID waa inuu ka weyn yahay 0.
	// -------------------------------------------------

	if id <= 0 {
		return nil, errors.New(
			"invalid dispense id",
		)
	}

	// -------------------------------------------------
	// Haddii ID-gu sax yahay,
	// Repository ayaa database-ka ka raadinaya.
	// -------------------------------------------------

	return s.repository.GetDispenseByID(id)
}

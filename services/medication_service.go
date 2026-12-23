package services

import (
	"errors"
	"strconv"
	"strings"

	"clinic-system/models"
	"clinic-system/repository"
)

// =====================================================
// MEDICATION SERVICE INTERFACE
// =====================================================
//
// Interface-kan wuxuu qeexayaa dhammaan shaqooyinka
// Medication Service uu qaban karo.
//
// Handler-ka wuxuu isticmaalaa MedicationService,
// Service-kuna wuxuu isticmaalaa MedicationRepository.
//
// Flow:
//
// Handler
//    ↓
// Medication Service
//    ↓
// Medication Repository
//    ↓
// database/sql
//    ↓
// PostgreSQL
//
// Service Layer wuxuu qabtaa:
// 1. Validation
// 2. Data cleaning
// 3. Business logic
// 4. Repository calls
//
// Service-ku MA qabto:
// ❌ HTTP
// ❌ Gin
// ❌ JSON response
// ❌ SQL query
//
// =====================================================

type MedicationService interface {

	// Ku dar medication cusub.
	AddMedication(
		req *models.CreateMedicationRequest,
	) (*models.Medication, error)

	// Soo qaado dhammaan medications.
	GetMedications() (
		[]models.Medication,
		error,
	)

	// Raadi medication iyadoo la adeegsanayo search query.
	SearchMedications(
		query string,
	) ([]models.Medication, error)

	// Soo qaado medication gaar ah iyadoo ID la isticmaalayo.
	GetMedicationByID(
		id string,
	) (*models.Medication, error)

	// Update garee medication.
	UpdateMedication(
		id string,
		req *models.UpdateMedicationRequest,
	) (*models.Medication, error)

	// Delete garee medication.
	DeleteMedication(
		id string,
	) error
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// medicationService waa implementation-ka
// MedicationService interface.
//
// repository:
// Waa MedicationRepository-ka Service-ku isticmaalo
// si uu database-ka ula xiriiro.
//
// =====================================================

type medicationService struct {
	repository repository.MedicationRepository
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewMedicationService wuxuu abuuraa Medication Service.
//
// Repository ayaa lagu siinayaa constructor-ka.
// Tani waa Dependency Injection.
//
// Tusaale:
//
// medicationRepo := repository.NewMedicationRepository(db)
// medicationService := services.NewMedicationService(medicationRepo)
//
// =====================================================

func NewMedicationService(
	repository repository.MedicationRepository,
) MedicationService {

	return &medicationService{
		repository: repository,
	}
}

// =====================================================
// ADD MEDICATION
// =====================================================
//
// Method-kan wuxuu ku darayaa medication cusub.
//
// Wuxuu sameynayaa:
// 1. Hubinta request-ka
// 2. Data cleaning
// 3. Validation
// 4. Repository call
//
// =====================================================

func (s *medicationService) AddMedication(
	req *models.CreateMedicationRequest,
) (*models.Medication, error) {

	// -------------------------------------------------
	// Hubi in request-ku aanu nil ahayn.
	// -------------------------------------------------
	//
	// Haddii req == nil yahay,
	// xog lama soo dirin.
	//

	if req == nil {
		return nil, errors.New(
			"request cannot be nil",
		)
	}

	// =================================================
	// CLEAN DATA
	// =================================================
	//
	// strings.TrimSpace() wuxuu ka saaraa spaces-ka
	// bilowga iyo dhammaadka text-ka.
	//
	// Tusaale:
	//
	// "  Paracetamol  "
	//
	// wuxuu noqonayaa:
	//
	// "Paracetamol"
	//
	// =================================================

	req.Name = strings.TrimSpace(
		req.Name,
	)

	req.Category = strings.TrimSpace(
		req.Category,
	)

	req.Dosage = strings.TrimSpace(
		req.Dosage,
	)

	// =================================================
	// VALIDATION
	// =================================================

	// -------------------------------------------------
	// Medication name waa required.
	// -------------------------------------------------

	if req.Name == "" {
		return nil, errors.New(
			"medication name is required",
		)
	}

	// -------------------------------------------------
	// Category waa required.
	//
	// Tusaale:
	// Antibiotic
	// Painkiller
	// Vitamin
	// -------------------------------------------------

	if req.Category == "" {
		return nil, errors.New(
			"category is required",
		)
	}

	// -------------------------------------------------
	// Dosage waa required.
	//
	// Tusaale:
	// 500mg
	// 10mg
	// 250mg
	// -------------------------------------------------

	if req.Dosage == "" {
		return nil, errors.New(
			"dosage is required",
		)
	}

	// -------------------------------------------------
	// Stock ma noqon karo number negative ah.
	//
	// Tusaale:
	// Stock = -5 ❌
	// Stock = 10  ✅
	// -------------------------------------------------

	if req.Stock < 0 {
		return nil, errors.New(
			"stock cannot be negative",
		)
	}

	// -------------------------------------------------
	// Price ma noqon karo number negative ah.
	//
	// Tusaale:
	// Price = -10 ❌
	// Price = 10  ✅
	// -------------------------------------------------

	if req.Price < 0 {
		return nil, errors.New(
			"price cannot be negative",
		)
	}

	// =================================================
	// REPOSITORY
	// =================================================
	//
	// Haddii validation-ka oo dhan sax yahay,
	// request-ka waxaa loo gudbinayaa Repository.
	//
	// Repository ayaa database-ka ku kaydinaya.
	//

	return s.repository.AddMedication(req)
}

// =====================================================
// GET MEDICATIONS
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa dhammaan medications.
//
// Input gaar ah uma baahna.
//
// Service-ku wuxuu si toos ah ugu yeerayaa Repository.
//
// =====================================================

func (s *medicationService) GetMedications() (
	[]models.Medication,
	error,
) {

	// Repository ayaa database-ka ka soo qaadaya
	// dhammaan medications-ka.

	return s.repository.GetMedications()
}

// =====================================================
// SEARCH MEDICATIONS
// =====================================================
//
// Method-kan wuxuu raadinayaa medications.
//
// Tusaale:
//
// GET /medications/search?q=para
//
// query = "para"
//
// =====================================================

func (s *medicationService) SearchMedications(
	query string,
) ([]models.Medication, error) {

	// -------------------------------------------------
	// Nadiifi search query-ga.
	// -------------------------------------------------
	//
	// "  para  "
	//
	// wuxuu noqonayaa:
	//
	// "para"
	//

	query = strings.TrimSpace(query)

	// -------------------------------------------------
	// Hubi in search query uu jiro.
	// -------------------------------------------------

	if query == "" {
		return nil, errors.New(
			"search query is required",
		)
	}

	// -------------------------------------------------
	// Haddii query-gu sax yahay,
	// Repository ayaa sameynaya search-ka.
	// -------------------------------------------------

	return s.repository.SearchMedications(
		query,
	)
}

// =====================================================
// GET MEDICATION BY ID
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa hal medication
// iyadoo ID la isticmaalayo.
//
// Tusaale:
//
// GET /medications/5
//
// c.Param("id") wuxuu keeni karaa:
//
// "5"
//
// Laakiin Service-ku wuxuu u baahan yahay int,
// sidaas darteed strconv.Atoi() ayaa loo isticmaalaa.
//
// =====================================================

func (s *medicationService) GetMedicationByID(
	id string,
) (*models.Medication, error) {

	// -------------------------------------------------
	// Nadiifi ID-ga.
	// -------------------------------------------------

	id = strings.TrimSpace(id)

	// -------------------------------------------------
	// Hubi in ID uu jiro.
	// -------------------------------------------------

	if id == "" {
		return nil, errors.New(
			"medication id is required",
		)
	}

	// -------------------------------------------------
	// String → Integer
	// -------------------------------------------------
	//
	// strconv.Atoi("5")
	//
	// wuxuu noqonayaa:
	//
	// 5
	//
	// Haddii string-ku aanu number ahayn,
	// error ayaa dhacaya.
	//

	medicationID, err := strconv.Atoi(id)

	// -------------------------------------------------
	// Hubi in conversion-ku sax yahay
	// iyo ID-gu ka weyn yahay 0.
	// -------------------------------------------------

	if err != nil || medicationID <= 0 {
		return nil, errors.New(
			"invalid medication id",
		)
	}

	// -------------------------------------------------
	// ID-ga saxda ah u dir Repository.
	// -------------------------------------------------

	return s.repository.GetMedicationByID(
		medicationID,
	)
}

// =====================================================
// UPDATE MEDICATION
// =====================================================
//
// Method-kan wuxuu update gareynayaa medication jira.
//
// Wuxuu sameynayaa:
// 1. Request validation
// 2. ID validation
// 3. Data cleaning
// 4. Field validation
// 5. Repository update
//
// =====================================================

func (s *medicationService) UpdateMedication(
	id string,
	req *models.UpdateMedicationRequest,
) (*models.Medication, error) {

	// -------------------------------------------------
	// Hubi request-ka.
	// -------------------------------------------------

	if req == nil {
		return nil, errors.New(
			"request cannot be nil",
		)
	}

	// -------------------------------------------------
	// Nadiifi ID-ga.
	// -------------------------------------------------

	id = strings.TrimSpace(id)

	// -------------------------------------------------
	// String → Integer
	// -------------------------------------------------

	medicationID, err := strconv.Atoi(id)

	// -------------------------------------------------
	// Hubi ID-ga.
	// -------------------------------------------------
	//
	// Tusaale:
	//
	// "abc" ❌
	// "0"   ❌
	// "-2"  ❌
	// "5"   ✅
	//

	if err != nil || medicationID <= 0 {
		return nil, errors.New(
			"invalid medication id",
		)
	}

	// =================================================
	// CLEAN DATA
	// =================================================
	//
	// Waxaan ka saaraynaa spaces-ka aan loo baahnayn.
	//

	req.Name = strings.TrimSpace(
		req.Name,
	)

	req.Category = strings.TrimSpace(
		req.Category,
	)

	req.Dosage = strings.TrimSpace(
		req.Dosage,
	)

	// =================================================
	// VALIDATION
	// =================================================

	// -------------------------------------------------
	// Medication name waa required.
	// -------------------------------------------------

	if req.Name == "" {
		return nil, errors.New(
			"medication name is required",
		)
	}

	// -------------------------------------------------
	// Category waa required.
	// -------------------------------------------------

	if req.Category == "" {
		return nil, errors.New(
			"category is required",
		)
	}

	// -------------------------------------------------
	// Dosage waa required.
	// -------------------------------------------------

	if req.Dosage == "" {
		return nil, errors.New(
			"dosage is required",
		)
	}

	// -------------------------------------------------
	// Stock ma noqon karo negative.
	// -------------------------------------------------

	if req.Stock < 0 {
		return nil, errors.New(
			"stock cannot be negative",
		)
	}

	// -------------------------------------------------
	// Price ma noqon karo negative.
	// -------------------------------------------------

	if req.Price < 0 {
		return nil, errors.New(
			"price cannot be negative",
		)
	}

	// =================================================
	// REPOSITORY UPDATE
	// =================================================
	//
	// Haddii validation-ku sax yahay,
	// ID-ga iyo xogta cusub waxaa loo dirayaa Repository.
	//

	return s.repository.UpdateMedication(
		medicationID,
		req,
	)
}

// =====================================================
// DELETE MEDICATION
// =====================================================
//
// Method-kan wuxuu delete gareynayaa medication.
//
// Tusaale:
//
// DELETE /medications/5
//
// id wuxuu marka hore yahay string,
// kadibna wuxuu noqonayaa integer.
//
// =====================================================

func (s *medicationService) DeleteMedication(
	id string,
) error {

	// -------------------------------------------------
	// Nadiifi ID-ga.
	// -------------------------------------------------

	id = strings.TrimSpace(id)

	// -------------------------------------------------
	// String → Integer
	// -------------------------------------------------

	medicationID, err := strconv.Atoi(id)

	// -------------------------------------------------
	// Hubi in ID-gu sax yahay.
	// -------------------------------------------------

	if err != nil || medicationID <= 0 {
		return errors.New(
			"invalid medication id",
		)
	}

	// -------------------------------------------------
	// Haddii ID-gu sax yahay,
	// Repository ayaa delete sameynaya.
	// -------------------------------------------------

	return s.repository.DeleteMedication(
		medicationID,
	)
}

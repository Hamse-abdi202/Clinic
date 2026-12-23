package services

import (
	"errors"
	"strings"

	"clinic-system/models"
	"clinic-system/repository"
)

// =====================================================
// LAB SERVICE INTERFACE
// =====================================================
//
// Interface-kan wuxuu qeexayaa shaqooyinka uu Lab Service
// awood u leeyahay inuu qabto.
//
// Handler-ka ayaa Service-kan isticmaala.
//
// Flow:
// Handler
//    ↓
// LabService
//    ↓
// LabRepository
//    ↓
// database/sql
//    ↓
// PostgreSQL
//
// Service Layer wuxuu qabtaa:
// 1. Validation
// 2. Business logic
// 3. Repository calls
//
// Service-ku MA qabto:
// ❌ Gin
// ❌ HTTP Response
// ❌ JSON Response
// ❌ SQL queries
//
// =====================================================

type LabService interface {

	// Samee codsi baaritaan laboratory ah.
	CreateLabRequest(
		req *models.CreateLabRequest,
	) (*models.LabRequest, error)

	// Soo qaado dhammaan lab requests.
	GetLabRequests() (
		[]models.LabRequest,
		error,
	)

	// Soo qaado hal lab request adigoo isticmaalaya ID.
	GetLabRequestByID(
		id int,
	) (*models.LabRequest, error)

	// Ku dar natiijada lab request.
	AddLabResult(
		req *models.AddLabResultRequest,
	) (*models.LabResult, error)

	// Soo qaado dhammaan lab results.
	GetLabResults() (
		[]models.LabResult,
		error,
	)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// labService waa implementation-ka LabService interface.
//
// repository:
// Waa LabRepository-ka Service-ku isticmaali doono
// si uu ula xiriiro database-ka.
//
// =====================================================

type labService struct {
	repository repository.LabRepository
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewLabService wuxuu abuuraa Lab Service cusub.
//
// repository ayaa constructor-ka lagu siinayaa.
// Tani waxaa la yiraahdaa Dependency Injection.
//
// Tusaale:
//
// labRepo := repository.NewLabRepository(db)
// labService := services.NewLabService(labRepo)
//
// =====================================================

func NewLabService(
	repository repository.LabRepository,
) LabService {

	return &labService{
		repository: repository,
	}
}

// =====================================================
// CREATE LAB REQUEST
// =====================================================
//
// Method-kan wuxuu sameynayaa Lab Request cusub.
//
// Shaqadiisu waa:
// 1. Hubinta request-ka
// 2. Nadiifinta xogta
// 3. Validation
// 4. U dirista Repository
//
// =====================================================

func (s *labService) CreateLabRequest(
	req *models.CreateLabRequest,
) (*models.LabRequest, error) {

	// -------------------------------------------------
	// Hubi in request-ku aanu nil ahayn.
	// -------------------------------------------------
	//
	// Haddii req == nil yahay, xog lama soo dirin.
	//
	// Tusaale:
	// req = nil
	//
	// Markaas Service-ku error ayuu soo celinayaa.
	//

	if req == nil {
		return nil, errors.New(
			"request cannot be nil",
		)
	}

	// -------------------------------------------------
	// TrimSpace
	// -------------------------------------------------
	//
	// strings.TrimSpace() wuxuu ka saaraa spaces-ka
	// bilowga iyo dhammaadka text-ka.
	//
	// Tusaale:
	//
	// "  Dr. Ahmed  "
	//
	// wuxuu noqonayaa:
	//
	// "Dr. Ahmed"
	//
	// -------------------------------------------------

	req.DoctorName = strings.TrimSpace(
		req.DoctorName,
	)

	req.PatientName = strings.TrimSpace(
		req.PatientName,
	)

	req.PatientPhone = strings.TrimSpace(
		req.PatientPhone,
	)

	req.TestName = strings.TrimSpace(
		req.TestName,
	)

	// -------------------------------------------------
	// Hubi Booking ID
	// -------------------------------------------------
	//
	// BookingID waa inuu ka weyn yahay 0.
	//
	// 0 ama number negative ah lama aqbalayo.
	//

	if req.BookingID <= 0 {
		return nil, errors.New(
			"booking_id is required",
		)
	}

	// -------------------------------------------------
	// Hubi Patient Name
	// -------------------------------------------------
	//
	// Patient name waa field muhiim ah.
	// Haddii uu empty yahay, request-ka lama aqbalayo.
	//

	if req.PatientName == "" {
		return nil, errors.New(
			"patient name is required",
		)
	}

	// -------------------------------------------------
	// Hubi Test Name
	// -------------------------------------------------
	//
	// Waa in la sheegaa baaritaanka laboratory-ga
	// ee bukaanka loo diray.
	//
	// Tusaale:
	// Blood Test
	// CBC
	// Malaria Test
	//
	// -------------------------------------------------

	if req.TestName == "" {
		return nil, errors.New(
			"test name is required",
		)
	}

	// -------------------------------------------------
	// Haddii validation-ku dhammaantood sax yihiin,
	// request-ka waxaa loo dirayaa Repository.
	//
	// Repository ayaa markaas database-ka ku kaydinaya.
	// -------------------------------------------------

	return s.repository.CreateLabRequest(req)
}

// =====================================================
// GET LAB REQUESTS
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa dhammaan Lab Requests.
//
// Service-ku halkan validation badan uma baahna,
// sababtoo ah wax input ah oo muhiim ah lama siinayo.
//
// Wuxuu si toos ah ugu gudbinayaa Repository.
//
// =====================================================

func (s *labService) GetLabRequests() (
	[]models.LabRequest,
	error,
) {

	// Repository ayaa database-ka ka soo qaadaya
	// dhammaan lab requests-ka.

	return s.repository.GetLabRequests()
}

// =====================================================
// GET LAB REQUEST BY ID
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa hal Lab Request
// iyadoo la adeegsanayo ID.
//
// Tusaale:
//
// GET /lab-requests/5
//
// id = 5
//
// =====================================================

func (s *labService) GetLabRequestByID(
	id int,
) (*models.LabRequest, error) {

	// -------------------------------------------------
	// Hubi ID-ga.
	// -------------------------------------------------
	//
	// ID waa inuu ka weyn yahay 0.
	//
	// Haddii:
	// id = 0
	// ama
	// id < 0
	//
	// error ayaa la soo celinayaa.
	//

	if id <= 0 {
		return nil, errors.New(
			"invalid lab request id",
		)
	}

	// -------------------------------------------------
	// Haddii ID-gu sax yahay,
	// Repository ayaa database-ka ka raadinaya.
	// -------------------------------------------------

	return s.repository.GetLabRequestByID(id)
}

// =====================================================
// ADD LAB RESULT
// =====================================================
//
// Method-kan wuxuu ku darayaa natiijada baaritaanka.
//
// Tusaale:
//
// Lab Request:
// CBC Test
//
// Result:
// Normal
//
// Service-ku wuxuu sameynayaa:
// 1. Request validation
// 2. Result cleanup
// 3. ID validation
// 4. Result validation
// 5. Repository call
//
// =====================================================

func (s *labService) AddLabResult(
	req *models.AddLabResultRequest,
) (*models.LabResult, error) {

	// -------------------------------------------------
	// Hubi request-ka.
	// -------------------------------------------------
	//
	// Haddii req == nil yahay,
	// request sax ah lama helin.
	//

	if req == nil {
		return nil, errors.New(
			"request cannot be nil",
		)
	}

	// -------------------------------------------------
	// Nadiifi Result-ka.
	// -------------------------------------------------
	//
	// Tusaale:
	//
	// "   Positive   "
	//
	// wuxuu noqonayaa:
	//
	// "Positive"
	//

	req.Result = strings.TrimSpace(
		req.Result,
	)

	// -------------------------------------------------
	// Hubi Lab Request ID.
	// -------------------------------------------------
	//
	// Result-ku waa inuu ku xirnaadaa
	// Lab Request sax ah.
	//

	if req.LabRequestID <= 0 {
		return nil, errors.New(
			"lab_request_id is required",
		)
	}

	// -------------------------------------------------
	// Hubi Result.
	// -------------------------------------------------
	//
	// Result-ka lama ogola inuu empty noqdo.
	//
	// Tusaale:
	//
	// Result = ""
	//
	// waa invalid.
	//

	if req.Result == "" {
		return nil, errors.New(
			"result is required",
		)
	}

	// -------------------------------------------------
	// Haddii validation-ku sax yahay,
	// Repository ayaa database-ka ku kaydinaya
	// Lab Result-ka.
	// -------------------------------------------------

	return s.repository.AddLabResult(req)
}

// =====================================================
// GET LAB RESULTS
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa dhammaan
// Lab Results-ka.
//
// Service-ku wuxuu request-ka u gudbinayaa
// Repository.
//
// =====================================================

func (s *labService) GetLabResults() (
	[]models.LabResult,
	error,
) {

	// Repository ayaa database-ka ka soo qaadaya
	// dhammaan lab results-ka.

	return s.repository.GetLabResults()
}

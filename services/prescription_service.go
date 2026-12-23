package services

import (
	"errors"
	"strings"

	"clinic-system/models"
	"clinic-system/repository"
)

// =====================================================
// PRESCRIPTION SERVICE INTERFACE
// =====================================================
//
// Interface-kan wuxuu qeexayaa shaqooyinka uu
// Prescription Service qaban karo.
//
// Flow:
//
// Prescription Handler
//        ↓
// Prescription Service
//        ↓
// Prescription Repository
//        ↓
// database/sql
//        ↓
// PostgreSQL
//
// Service-ku wuxuu qabtaa:
// 1. Validation
// 2. Data cleaning
// 3. Business logic
// 4. Hubinta Booking
// 5. Hubinta Doctor
// 6. Hubinta Booking Status
// 7. Repository calls
//
// Service-ku MA qabto:
// ❌ Gin
// ❌ HTTP Response
// ❌ JSON Response
// ❌ SQL Query
//
// =====================================================

type PrescriptionService interface {

	// Samee prescription cusub.
	CreatePrescription(
		req models.PrescriptionRequest,
	) (*models.PrescriptionCreatedResponse, error)

	// Soo qaado dhammaan prescriptions.
	GetPrescriptions() (
		[]models.Prescription,
		error,
	)

	// Dispense garee prescriptions badan.
	DispensePrescriptions(
		req models.DispensePrescriptionsRequest,
	) ([]models.DispensedMedicine, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// prescriptionService waa implementation-ka
// PrescriptionService interface.
//
// repository:
// Waa PrescriptionRepository-ka Service-ku isticmaalo
// si uu database-ka ula xiriiro.
//
// =====================================================

type prescriptionService struct {
	repository repository.PrescriptionRepository
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewPrescriptionService wuxuu abuuraa
// Prescription Service cusub.
//
// Repository ayaa lagu siinayaa constructor-ka.
// Tani waa Dependency Injection.
//
// Tusaale:
//
// prescriptionRepo := repository.NewPrescriptionRepository(db)
//
// prescriptionService := services.NewPrescriptionService(
//     prescriptionRepo,
// )
//
// =====================================================

func NewPrescriptionService(
	repo repository.PrescriptionRepository,
) PrescriptionService {

	return &prescriptionService{
		repository: repo,
	}
}

// =====================================================
// CREATE PRESCRIPTION
// =====================================================
//
// Method-kan wuxuu sameynayaa prescription cusub.
//
// Wuxuu hubinayaa:
//
// 1. Booking ID
// 2. Doctor ID
// 3. Diagnosis
// 4. Medications
// 5. Booking inuu jiro
// 6. Doctor inuu booking-ka leeyahay
// 7. Booking status
// 8. Kadib wuxuu u dirayaa Repository
//
// =====================================================

func (s *prescriptionService) CreatePrescription(
	req models.PrescriptionRequest,
) (*models.PrescriptionCreatedResponse, error) {

	// =================================================
	// BOOKING ID
	// =================================================
	//
	// Prescription-ku waa inuu ku xirnaadaa booking.
	//
	// BookingID waa inuu ka weyn yahay 0.
	//
	// Tusaale:
	//
	// BookingID = 0  ❌
	// BookingID = -1 ❌
	// BookingID = 10 ✅
	//
	// =================================================

	if req.BookingID <= 0 {
		return nil, errors.New(
			"booking id is required",
		)
	}

	// =================================================
	// DOCTOR ID
	// =================================================
	//
	// Prescription-ka waxaa qoraya doctor.
	//
	// Sidaas darteed DoctorID waa inuu sax yahay.
	//

	if req.DoctorID <= 0 {
		return nil, errors.New(
			"doctor id is required",
		)
	}

	// =================================================
	// DIAGNOSIS
	// =================================================
	//
	// TrimSpace wuxuu ka saarayaa spaces-ka
	// bilowga iyo dhammaadka diagnosis-ka.
	//
	// Tusaale:
	//
	// "  Malaria  "
	//
	// wuxuu noqonayaa:
	//
	// "Malaria"
	//
	// Diagnosis-ka halkan optional ayuu noqon karaa.
	// Sidaa darteed haddii uu empty yahay,
	// error lama soo celinayo.
	//
	// =================================================

	req.Diagnosis = strings.TrimSpace(
		req.Diagnosis,
	)

	// Diagnosis haddii aad rabto optional waad ka tagi kartaa.

	// =================================================
	// MEDICATIONS
	// =================================================
	//
	// Prescription waa inuu leeyahay ugu yaraan
	// hal medication.
	//
	// Haddii list-ku empty yahay,
	// prescription lama abuuri karo.
	//

	if len(req.Medications) == 0 {
		return nil, errors.New(
			"at least one medication is required",
		)
	}

	// -------------------------------------------------
	// Hubi medication kasta oo ku jira prescription-ka.
	// -------------------------------------------------
	//
	// Waxaa la hubinayaa:
	//
	// 1. Medication ID
	// 2. Quantity
	//
	// -------------------------------------------------

	for _, med := range req.Medications {

		// -------------------------------------------------
		// Medication ID waa inuu sax yahay.
		// -------------------------------------------------

		if med.MedicationID <= 0 {
			return nil, errors.New(
				"invalid medication id",
			)
		}

		// -------------------------------------------------
		// Quantity waa inay ka weyn tahay 0.
		//
		// Tusaale:
		//
		// Quantity = 0  ❌
		// Quantity = -2 ❌
		// Quantity = 5  ✅
		// -------------------------------------------------

		if med.Quantity <= 0 {
			return nil, errors.New(
				"invalid medication quantity",
			)
		}
	}

	// =================================================
	// GET BOOKING
	// =================================================
	//
	// Hadda waxaan repository-ka ka raadinaynaa
	// booking-ka uu prescription-ku ku xiran yahay.
	//
	// Tusaale:
	//
	// BookingID = 10
	//
	// Repository:
	// → raadi booking 10
	//
	// =================================================

	booking, err :=
		s.repository.GetBookingForPrescription(
			req.BookingID,
		)

	// -------------------------------------------------
	// Haddii booking-ka la waayo ama database error
	// dhaco, process-ka waa la joojinayaa.
	// -------------------------------------------------

	if err != nil {
		return nil, err
	}

	// =================================================
	// CHECK DOCTOR
	// =================================================
	//
	// Halkan waxaan hubineynaa in doctor-ka request-ka
	// soo diray uu yahay doctor-ka booking-ka leh.
	//
	// Tusaale:
	//
	// Booking DoctorID = 5
	// Request DoctorID = 5
	//
	// → waa sax ✅
	//
	// Laakiin:
	//
	// Booking DoctorID = 5
	// Request DoctorID = 8
	//
	// → lama ogola ❌
	//
	// =================================================

	if booking.DoctorID != req.DoctorID {
		return nil, errors.New(
			"doctor not assigned to this booking",
		)
	}

	// =================================================
	// CHECK BOOKING STATUS
	// =================================================
	//
	// Waxaan hubineynaa xaaladda booking-ka.
	//
	// Marka hore:
	//
	// strings.TrimSpace()
	// → spaces-ka ayuu saaraa.
	//
	// strings.ToLower()
	// → lowercase ayuu ka dhigaa.
	//
	// =================================================

	status := strings.ToLower(
		strings.TrimSpace(booking.Status),
	)

	// -------------------------------------------------
	// Switch wuxuu go'aaminayaa waxa laga yeelayo
	// status kasta.
	// -------------------------------------------------

	switch status {

	// -------------------------------------------------
	// PENDING iyo CHECKED-IN waa la ogol yahay.
	// -------------------------------------------------

	case "pending", "checked-in":

		// OK
		//
		// Booking-ku wuxuu weli ku jiraa xaalad
		// prescription loo qori karo.

	// -------------------------------------------------
	// COMPLETED:
	// Booking horey ayuu u dhammaaday,
	// prescription cusub lama siin karo.
	// -------------------------------------------------

	case "completed":
		return nil, errors.New(
			"completed booking cannot receive prescription",
		)

	// -------------------------------------------------
	// CANCELLED:
	// Booking la cancel gareeyay,
	// prescription lama siin karo.
	// -------------------------------------------------

	case "cancelled":
		return nil, errors.New(
			"cancelled booking cannot receive prescription",
		)

	// -------------------------------------------------
	// Status kale oo aan la aqoon:
	// lama ogola.
	// -------------------------------------------------

	default:
		return nil, errors.New(
			"booking is not active",
		)
	}

	// =================================================
	// CREATE
	// =================================================
	//
	// Haddii dhammaan validation-ku sax yihiin,
	// hadda prescription-ka waxaa loo gudbinayaa
	// Repository.
	//
	// Waxaa loo gudbinayaa:
	//
	// req
	// booking
	//
	// Repository ayaa database-ka ku kaydinaya
	// prescription-ka.
	//
	// =================================================

	prescriptionIDs, err :=
		s.repository.CreatePrescriptions(
			req,
			booking,
		)

	// -------------------------------------------------
	// Haddii database operation-ku error bixiyo,
	// error-ka waa la soo celinayaa.
	// -------------------------------------------------

	if err != nil {
		return nil, err
	}

	// =================================================
	// RESPONSE
	// =================================================
	//
	// Haddii prescription-ka si guul leh loo abuuray,
	// waxaan diyaarineynaa response-ka.
	//
	// Response-ku wuxuu soo celinayaa:
	//
	// - Booking ID
	// - Doctor ID
	// - Patient Name
	// - Patient Phone
	// - Prescription IDs
	//
	// =================================================

	return &models.PrescriptionCreatedResponse{
		BookingID:       req.BookingID,
		DoctorID:        req.DoctorID,
		PatientName:     booking.PatientName,
		PatientPhone:    booking.PatientPhone,
		PrescriptionIDs: prescriptionIDs,
	}, nil
}

// =====================================================
// GET PRESCRIPTIONS
// =====================================================
//
// Method-kan wuxuu soo qaadanayaa dhammaan
// prescriptions-ka.
//
// Service-ku wuxuu si toos ah ugu yeerayaa Repository.
//
// =====================================================

func (s *prescriptionService) GetPrescriptions() (
	[]models.Prescription,
	error,
) {

	// Repository ayaa database-ka ka soo qaadaya
	// dhammaan prescriptions-ka.

	return s.repository.GetPrescriptions()
}

// =====================================================
// DISPENSE PRESCRIPTIONS
// =====================================================
//
// Method-kan wuxuu dispense gareynayaa
// prescriptions badan hal request gudaheed.
//
// Tusaale:
//
// PrescriptionIDs:
// [1, 2, 3]
//
// DispensedBy:
// "Pharmacist"
//
// =====================================================

func (s *prescriptionService) DispensePrescriptions(
	req models.DispensePrescriptionsRequest,
) ([]models.DispensedMedicine, error) {

	// =================================================
	// IDS
	// =================================================
	//
	// Waa inuu jiraa ugu yaraan hal Prescription ID.
	//
	// Haddii list-ku empty yahay:
	//
	// [] → ❌
	//
	// =================================================

	if len(req.PrescriptionIDs) == 0 {
		return nil, errors.New(
			"prescription ids are required",
		)
	}

	// =================================================
	// DISPENSED BY
	// =================================================
	//
	// Waxaan nadiifineynaa magaca qofka
	// daawooyinka dispense gareynaya.
	//

	req.DispensedBy = strings.TrimSpace(
		req.DispensedBy,
	)

	// -------------------------------------------------
	// Haddii magaca qofka dispense gareynaya
	// uu empty yahay, error ayaa la soo celinayaa.
	//
	// Halkan default value ma jirto.
	// Waa required.
	// -------------------------------------------------

	if req.DispensedBy == "" {
		return nil, errors.New(
			"dispensed by is required",
		)
	}

	// =================================================
	// VALIDATE IDS
	// =================================================
	//
	// seen map waxaa loo isticmaalaa in lagu ogaado
	// haddii Prescription ID isku mid ah laba jeer
	// lagu soo diray request-ka.
	//
	// Tusaale:
	//
	// [1, 2, 3]    → sax ✅
	//
	// [1, 2, 1]    → duplicate ❌
	//
	// =================================================

	seen := make(map[int]bool)

	// -------------------------------------------------
	// Loop ku dhex mar dhammaan Prescription IDs.
	// -------------------------------------------------

	for _, id := range req.PrescriptionIDs {

		// ---------------------------------------------
		// Hubi ID kasta.
		//
		// ID waa inuu ka weyn yahay 0.
		// ---------------------------------------------

		if id <= 0 {
			return nil, errors.New(
				"invalid prescription id",
			)
		}

		// ---------------------------------------------
		// Hubi duplicate.
		//
		// Haddii ID hore loo arkay,
		// request-ku invalid ayuu noqonayaa.
		// ---------------------------------------------

		if seen[id] {
			return nil, errors.New(
				"duplicate prescription id",
			)
		}

		// ---------------------------------------------
		// ID-ga ku kaydi map-ka si marka dambe
		// loo ogaado inuu horey u yimid.
		// ---------------------------------------------

		seen[id] = true
	}

	// =================================================
	// REPOSITORY
	// =================================================
	//
	// Dhammaan validation-ka kadib,
	// request-ka waxaa loo gudbinayaa Repository.
	//
	// Repository ayaa qabanaya database operations-ka
	// ee dispense-ka.
	//
	// =================================================

	return s.repository.DispensePrescriptions(req)
}

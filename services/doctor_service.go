package services

import (
	"errors"
	"strings"

	"clinic-system/models"
	"clinic-system/repository"
)

// =====================================================
// DOCTOR SERVICE
// =====================================================
//
// DoctorService waa Service Layer-ka maamula
// dhammaan business logic-ka la xiriira Doctor.
//
// Flow-ka system-ka:
//
// Handler
//    ↓
// Service
//    ↓
// Repository
//    ↓
// database/sql
//    ↓
// PostgreSQL
//
// Service-ku wuxuu qabtaa:
//
// 1. Validation
// 2. Business logic
// 3. Repository calls
//
// Service-ku MA qabto:
//
// ❌ Gin
// ❌ HTTP
// ❌ JSON
// ❌ SQL
//
// Tusaale:
//
// Handler wuxuu leeyahay:
// c.ShouldBindJSON(...)
//
// Laakiin Service-ku ma isticmaalo Gin.
// Service-ku wuxuu qaataa model/request oo keliya.
//
// =====================================================

type DoctorService struct {

	// repo wuxuu isku xirayaa Doctor Service
	// iyo Doctor Repository.
	//
	// Repository-ga ayaa mas'uul ka ah
	// database operations-ka.

	repo repository.DoctorRepository
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewDoctorService wuxuu abuuraa DoctorService cusub.
//
// Repository-ga ayaa constructor-ka lagu siinayaa.
//
// Tusaale:
//
// doctorRepo := repository.NewDoctorRepository(db)
//
// doctorService := services.NewDoctorService(
//     doctorRepo,
// )
//
// =====================================================

func NewDoctorService(
	repo repository.DoctorRepository,
) *DoctorService {

	return &DoctorService{
		repo: repo,
	}
}

// =====================================================
// CREATE DOCTOR
// =====================================================
//
// POST /doctors
//
// Method-kan wuxuu abuuraa Doctor cusub.
//
// Flow:
//
// Handler
//    ↓
// CreateDoctor()
//    ↓
// Validate Name
//    ↓
// Validate Specialization
//    ↓
// Validate Phone
//    ↓
// Create Doctor Model
//    ↓
// Repository
//    ↓
// PostgreSQL
//
// =====================================================

func (s *DoctorService) CreateDoctor(
	req models.CreateDoctorRequest,
) (*models.Doctor, error) {

	// -----------------------------
	// VALIDATE NAME
	// -----------------------------
	//
	// strings.TrimSpace() wuxuu ka saaraya
	// spaces-ka bilowga iyo dhammaadka.
	//
	// Tusaale:
	//
	// "  Dr. Ahmed  "
	//
	// wuxuu noqonayaa:
	//
	// "Dr. Ahmed"

	name := strings.TrimSpace(req.Name)

	// Haddii magaca doctor-ku madhan yahay,
	// doctor lama abuuri karo.

	if name == "" {
		return nil, errors.New("name is required")
	}

	// -----------------------------
	// VALIDATE SPECIALIZATION
	// -----------------------------
	//
	// Specialization waa takhasuska doctor-ka.
	//
	// Tusaale:
	//
	// Cardiologist
	// Dentist
	// Pediatrician

	specialization := strings.TrimSpace(
		req.Specialization,
	)

	// Specialization waa inuu jiraa.

	if specialization == "" {
		return nil, errors.New(
			"specialization is required",
		)
	}

	// -----------------------------
	// VALIDATE PHONE
	// -----------------------------
	//
	// Phone number-ka doctor-ka ayaa la hubinayaa.

	phone := strings.TrimSpace(req.Phone)

	// Phone waa inuu jiraa.

	if phone == "" {
		return nil, errors.New(
			"phone is required",
		)
	}

	// -----------------------------
	// CREATE DOCTOR MODEL
	// -----------------------------
	//
	// Halkan waxaa laga sameynayaa
	// models.Doctor object.
	//
	// Xogta la nadiifiyay ayaa lagu gelinayaa model-ka.

	doctor := &models.Doctor{
		Name:           name,
		Specialization: specialization,
		Phone:          phone,
	}

	// -----------------------------
	// SAVE TO DATABASE
	// -----------------------------
	//
	// Doctor-ka waxaa Repository loo dirayaa
	// si database-ka loogu kaydiyo.
	//
	// Service-ku SQL ma qoro.
	// Repository-ga ayaa SQL qabta.

	err := s.repo.CreateDoctor(doctor)

	if err != nil {
		return nil, err
	}

	// CreateDoctor repository-ga
	// wuxuu RETURNING id sameynayaa.
	//
	// Sidaas darteed doctor-ka hadda
	// wuxuu leeyahay ID-ga database-ka.
	//
	// Doctor-ka la abuuray ayaa dib loo celinayaa.

	return doctor, nil
}

// =====================================================
// GET ALL DOCTORS
// =====================================================
//
// GET /doctors
//
// Method-kan wuxuu soo helayaa dhammaan doctors-ka.
//
// Flow:
//
// Handler
//    ↓
// GetDoctors()
//    ↓
// Repository.GetDoctors()
//    ↓
// PostgreSQL
//    ↓
// Doctors
//
// =====================================================

func (s *DoctorService) GetDoctors() (
	[]models.Doctor,
	error,
) {

	// Repository ayaa laga codsanayaa
	// dhammaan doctors-ka.

	doctors, err := s.repo.GetDoctors()

	// Haddii database/repository error dhaco,
	// error-ka ayaa dib loo celinayaa.

	if err != nil {
		return nil, err
	}

	// Haddii wax walba sax yihiin,
	// doctors list ayaa la celinayaa.

	return doctors, nil
}

// =====================================================
// GET DOCTOR BY NAME
// =====================================================
//
// Method-kan wuxuu doctor ku raadinayaa name.
//
// Waxaa loo isticmaali karaa:
//
// - Search
// - Hubinta doctor
// - Helitaanka doctor gaar ah
//
// =====================================================

func (s *DoctorService) GetDoctorByName(
	name string,
) (*models.Doctor, error) {

	// Name-ka waxaa laga saaraya
	// spaces-ka bilowga iyo dhammaadka.

	name = strings.TrimSpace(name)

	// Haddii name madhan yahay,
	// search lama sameyn karo.

	if name == "" {
		return nil, errors.New(
			"doctor name is required",
		)
	}

	// Name-ka Repository ayaa loo dirayaa
	// si database-ka looga raadiyo doctor-ka.

	return s.repo.GetDoctorByName(name)
}

// =====================================================
// DOCTOR DASHBOARD
// =====================================================
//
// GET /doctors/:id/dashboard
//
// Method-kan wuxuu soo helayaa dashboard-ka
// doctor gaar ah.
//
// Tusaale:
//
// GET /doctors/5/dashboard
//
// doctorID = 5
//
// =====================================================

func (s *DoctorService) GetDoctorDashboard(
	doctorID int,
) (*models.DoctorDashboard, error) {

	// -----------------------------
	// VALIDATE DOCTOR ID
	// -----------------------------
	//
	// ID waa inuu ka weyn yahay 0.
	//
	// 0 ama negative ID ma noqon karo
	// doctor ID sax ah.

	if doctorID <= 0 {
		return nil, errors.New(
			"invalid doctor id",
		)
	}

	// -----------------------------
	// GET DASHBOARD
	// -----------------------------
	//
	// Dashboard-ka waxaa Repository
	// laga soo qaadanayaa.

	return s.repo.GetDoctorDashboard(doctorID)
}

// =====================================================
// DOCTOR STATS
// =====================================================
//
// GET /doctors/:id/stats
//
// Method-kan wuxuu soo helayaa statistics-ka
// doctor gaar ah.
//
// Tusaale:
//
// GET /doctors/5/stats
//
// =====================================================

func (s *DoctorService) GetDoctorStats(
	doctorID int,
) (*models.DoctorStats, error) {

	// -----------------------------
	// VALIDATE DOCTOR ID
	// -----------------------------
	//
	// Doctor ID waa inuu sax yahay.

	if doctorID <= 0 {
		return nil, errors.New(
			"invalid doctor id",
		)
	}

	// -----------------------------
	// GET STATS
	// -----------------------------
	//
	// Stats-ka Repository ayaa laga soo qaadanayaa.

	return s.repo.GetDoctorStats(doctorID)
}

// =====================================================
// DOCTOR BOOKINGS
// =====================================================
//
// GET /doctors/:id/bookings
//
// Method-kan wuxuu soo helayaa dhammaan bookings-ka
// doctor gaar ah.
//
// Tusaale:
//
// GET /doctors/5/bookings
//
// =====================================================

func (s *DoctorService) GetDoctorBookings(
	doctorID int,
) ([]models.Booking, error) {

	// -----------------------------
	// VALIDATE DOCTOR ID
	// -----------------------------
	//
	// Doctor ID waa inuu ka weyn yahay 0.

	if doctorID <= 0 {
		return nil, errors.New(
			"invalid doctor id",
		)
	}

	// -----------------------------
	// GET BOOKINGS
	// -----------------------------
	//
	// Repository ayaa laga soo helayaa
	// bookings-ka doctor-kaas.

	bookings, err := s.repo.GetDoctorBookings(
		doctorID,
	)

	// Haddii Repository error soo celiyo,
	// error-ka ayaa dib loo celinayaa.

	if err != nil {
		return nil, err
	}

	// Haddii successful yahay,
	// bookings-ka ayaa la celinayaa.

	return bookings, nil
}

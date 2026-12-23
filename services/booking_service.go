package services

import (
	"fmt"
	"strings"
	"time"

	"clinic-system/models"
	"clinic-system/repository"
)

// BOOKING SERVICE
// BookingService waa qaybta Service Layer-ka ee maamusha
// business logic-ka la xiriira bookings/appointments.
// Flow-ka guud:
// Handler
//    ↓
// BookingService
//    ↓
// BookingRepository
//    ↓
// PostgreSQL
// Service-ku wuxuu qabtaa:
// 1. Validation
// 2. Hubinta doctor availability
// 3. Hubinta booking status
// 4. Appointment time parsing
// 5. Go'aaminta business rules

type BookingService struct {

	// Repo wuxuu isku xirayaa Booking Service
	// iyo Booking Repository.
	//
	// Service-ku wuxuu Repo u isticmaalaa inuu:
	//
	// - helo bookings
	// - abuuro booking
	// - update gareeyo booking
	// - delete gareeyo booking
	// - hubiyo doctor availability
	// - beddelo status
	Repo repository.BookingRepository
}

// NewBookingService wuxuu abuuraa BookingService cusub.
// Repository-ga ayaa constructor-ka lagu siinayaa.
// Tusaale:
// bookingService := NewBookingService(bookingRepo)

func NewBookingService(
	repo repository.BookingRepository,
) *BookingService {

	return &BookingService{
		Repo: repo,
	}
}

// CREATE BOOKING
// POST /bookings
// Method-kan wuxuu abuuraa booking cusub.
// Flow:
// Request
//   ↓
// Validate Doctor
//   ↓
// Validate Patient
//   ↓
// Validate Appointment Time
//   ↓
// Check Doctor Availability
//   ↓
// Create Booking
//   ↓
// Get Created Booking

func (s *BookingService) CreateBooking(
	req models.CreateBookingRequest,
) (*models.Booking, error) {

	// Doctor ID waa inuu noqdaa number ka weyn 0.
	// Haddii DoctorID uu yahay 0 ama negative,
	// booking lama abuuri karo.

	if req.DoctorID <= 0 {
		return nil, fmt.Errorf("doctor id is required")
	}

	// TrimSpace wuxuu ka saarayaa spaces-ka
	// bilowga iyo dhammaadka magaca.
	// Tusaale:
	// "  Ahmed Ali  "
	// wuxuu noqonayaa:
	// "Ahmed Ali"

	patientName := strings.TrimSpace(req.PatientName)

	// Haddii magaca bukaanku madhan yahay,
	// booking lama sameyn karo.

	if patientName == "" {
		return nil, fmt.Errorf("patient name is required")
	}
	// Phone-ka sidoo kale spaces-ka ayaa laga saarayaa.
	patientPhone := strings.TrimSpace(req.PatientPhone)

	// Phone waa inuu jiraa.
	if patientPhone == "" {
		return nil, fmt.Errorf("patient phone is required")
	}
	// Appointment time waa waqtiga ballanta.

	appointmentText := strings.TrimSpace(
		req.AppointmentTime,
	)

	// Haddii appointment time aan la soo dirin,
	// error ayaa la celinayaa.
	if appointmentText == "" {
		return nil, fmt.Errorf(
			"appointment time is required",
		)
	}

	// Appointment time-ka string ahaan loo soo diray
	// waxaa loo beddelayaa time.Time.
	// parseAppointmentTime wuxuu aqbalayaa
	// formats kala duwan.
	appointmentTime, err := parseAppointmentTime(
		appointmentText,
	)

	if err != nil {
		return nil, err
	}
	// Halkan waxaa lagu hubinayaa haddii doctor-ku
	// waqtigaas horey booking ugu leeyahay.
	// Tani waa business logic muhiim ah:
	// Doctor hal waqti laba bukaan lama siin karo.

	booked, err := s.Repo.IsDoctorBooked(
		req.DoctorID,
		appointmentTime,
	)

	if err != nil {
		return nil, err
	}

	// Haddii doctor-ku waqtigaas booking leeyahay,
	// booking cusub lama abuuri karo.

	if booked {
		return nil, fmt.Errorf(
			"doctor is already booked at this time",
		)
	}
	// Create booking
	// Halkan waxaa laga sameynayaa Booking object.
	// Status-ka cusub waxaa default ahaan loo dhigaya://
	// "pending"

	booking := &models.Booking{
		DoctorID:        req.DoctorID,
		PatientName:     patientName,
		PatientPhone:    patientPhone,
		AppointmentTime: appointmentTime,
		Reason:          strings.TrimSpace(req.Reason),
		Status:          "pending",
	}

	// Booking-ka waxaa Repository loo dirayaa
	// si database loogu kaydiyo.

	if err := s.Repo.CreateBooking(booking); err != nil {
		return nil, err
	}

	// Marka booking la abuuro,
	// booking-ka cusub ID ayuu helayaa.
	// GetByID waxaa loo isticmaalaa in booking-ka
	// database-ka laga soo celiyo.

	return s.Repo.GetByID(booking.ID)
}

// GET ALL BOOKINGS
// Method-kan wuxuu soo qaadaa bookings-ka.
// Haddii doctorID la soo diro,
// wuxuu soo celinayaa bookings-ka doctor-kaas.
// Haddii doctorID uusan jirin,
// wuxuu soo celinayaa dhammaan bookings-ka.

func (s *BookingService) GetBookings(
	doctorID int,
) ([]models.Booking, error) {

	// Haddii doctorID ka weyn yahay 0,
	// bookings-ka doctor-kaas oo keliya ayaa la raadinayaa.

	if doctorID > 0 {
		return s.Repo.GetByDoctor(doctorID)
	}

	// Haddii doctorID aan la siin,
	// dhammaan bookings ayaa la soo celinayaa.

	return s.Repo.GetAll()
}

// GET BY USER ID
// Method-kan wuxuu soo helayaa bookings-ka
// user gaar ah.
func (s *BookingService) GetBookingsByUserID(
	userID int,
) ([]models.Booking, error) {

	// User ID waa inuu noqdaa number ka weyn 0.
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user id")
	}
	// Repository ayaa laga soo helayaa
	// bookings-ka user-kaas.

	return s.Repo.GetByUserID(userID)
}

// GET BY ID
// Method-kan wuxuu soo helayaa booking
// iyadoo la adeegsanayo booking ID.

func (s *BookingService) GetBookingByID(
	id int,
) (*models.Booking, error) {

	// Booking ID waa inuu sax yahay.

	if id <= 0 {
		return nil, fmt.Errorf("invalid booking id")
	}

	// Booking-ka Repository ayaa laga soo qaadanayaa.

	return s.Repo.GetByID(id)
}

// GET PATIENT + DOCTOR
// Method-kan wuxuu soo helayaa xogta booking-ka
// iyadoo lala xiriirinayo patient iyo doctor.
//
// Tusaale ahaan xogta laga yaabo inay ku jirto:
//
// - Patient
// - Doctor
// - Booking
//

func (s *BookingService) GetBookingPatientDoctor(
	id int,
) (interface{}, error) {

	// Booking ID waa inuu sax yahay.

	if id <= 0 {
		return nil, fmt.Errorf("invalid booking id")
	}

	// Repository ayaa soo saaraya
	// xogta Patient + Doctor + Booking.

	return s.Repo.GetBookingPatientDoctor(id)
}

// =====================================================
// UPDATE BOOKING
// =====================================================
//
// Method-kan wuxuu update gareeyaa booking jira.
// Waxaa la hubinayaa:
// 1. Booking ID
// 2. Doctor ID
// 3. Patient name
// 4. Patient phone
// 5. Appointment time
// 6. Booking status
// 7. Doctor availability
func (s *BookingService) UpdateBooking(
	req models.UpdateBookingRequest,
) (*models.Booking, error) {

	// Booking ID waa inuu jiraa.

	if req.ID <= 0 {
		return nil, fmt.Errorf("booking id is required")
	}

	// Doctor ID waa inuu jiraa.

	if req.DoctorID <= 0 {
		return nil, fmt.Errorf("doctor id is required")
	}

	// -----------------------------
	// Validate patient name
	// -----------------------------

	patientName := strings.TrimSpace(
		req.PatientName,
	)

	if patientName == "" {
		return nil, fmt.Errorf("patient name is required")
	}

	// -----------------------------
	// Validate patient phone
	// -----------------------------

	patientPhone := strings.TrimSpace(
		req.PatientPhone,
	)

	if patientPhone == "" {
		return nil, fmt.Errorf("patient phone is required")
	}

	// -----------------------------
	// Validate appointment time
	// -----------------------------
	//
	// Appointment time-ka string-ka waxaa loo beddelayaa
	// time.Time.

	appointmentTime, err := parseAppointmentTime(
		req.AppointmentTime,
	)

	if err != nil {
		return nil, err
	}
	// Status-ka waxaa loo beddelayaa lowercase
	// waxaana laga saaraya spaces-ka.

	status := strings.ToLower(
		strings.TrimSpace(req.Status),
	)

	// Haddii status aan la soo dirin,
	// default wuxuu noqonayaa pending.

	if status == "" {
		status = "pending"
	}

	// Hubi in status-ku yahay mid system-ku aqbalayo.

	if !validBookingStatus(status) {
		return nil, fmt.Errorf(
			"invalid booking status",
		)
	}

	// Booking-kii hore ayaa database-ka laga soo qaadanayaa.
	// Waxaa muhiim u ah in la ogaado:
	// - Doctor-kii hore
	// - Appointment time-kii hore

	existing, err := s.Repo.GetByID(req.ID)

	if err != nil {
		return nil, err
	}

	// -----------------------------
	// Check doctor availability
	// -----------------------------
	//
	// Haddii doctor-ka la beddelay AMA
	// appointment time-ka la beddelay,
	// waa in availability mar kale la hubiyaa.

	if existing.DoctorID != req.DoctorID ||
		!existing.AppointmentTime.Equal(appointmentTime) {

		booked, err := s.Repo.IsDoctorBooked(
			req.DoctorID,
			appointmentTime,
		)

		if err != nil {
			return nil, err
		}

		// Haddii doctor-ku waqtigaas horey u booked yahay,
		// update-ka waa la diidayaa.

		if booked {
			return nil, fmt.Errorf(
				"doctor is already booked at this time",
			)
		}
	}
	// Xogta cusub waxaa lagu diyaarinayaa Booking object.

	booking := &models.Booking{
		ID:              req.ID,
		DoctorID:        req.DoctorID,
		PatientName:     patientName,
		PatientPhone:    patientPhone,
		AppointmentTime: appointmentTime,
		Reason:          strings.TrimSpace(req.Reason),
		Status:          status,
	}

	// Booking-ka database ayaa lagu update-gareynayaa.

	if err := s.Repo.UpdateBooking(booking); err != nil {
		return nil, err
	}

	// Booking-ka updated-ka ah ayaa database-ka
	// dib looga soo qaadayaa.

	return s.Repo.GetByID(req.ID)
}

// =====================================================
// CHECK IN
// =====================================================
//
// CheckIn wuxuu booking-ka status-kiisa u beddelayaa:
//
// "checked-in"
//
// Laakiin marka hore waxaa la hubinayaa
// xaaladda booking-ka hadda.
//
// =====================================================

func (s *BookingService) CheckIn(
	id int,
) error {

	// Booking ID waa inuu sax yahay.

	if id <= 0 {
		return fmt.Errorf("invalid booking id")
	}

	// Booking-ka hadda jira ayaa database-ka laga soo qaadayaa.

	booking, err := s.Repo.GetByID(id)

	if err != nil {
		return err
	}

	// Status-ka waxaa loo beddelayaa lowercase
	// waxaana laga saaraya spaces-ka.

	status := strings.ToLower(
		strings.TrimSpace(booking.Status),
	)

	// =================================================
	// CHECK CURRENT STATUS
	// =================================================
	//
	// switch waxaa loo isticmaalaa in lagu hubiyo
	// status-ka booking-ka.

	switch status {

	// Booking la cancel gareeyay lama check-in gareyn karo.
	case "cancelled":
		return fmt.Errorf(
			"cancelled booking cannot be checked-in",
		)

	// Booking completed ah mar kale lama check-in gareyn karo.
	case "completed":
		return fmt.Errorf(
			"booking is already completed",
		)

	// Haddii horey check-in loo sameeyay,
	// mar labaad lama sameyn karo.
	case "checked-in":
		return fmt.Errorf(
			"booking is already checked-in",
		)
	}

	// Haddii status-ku oggol yahay check-in,
	// status-ka waxaa loo beddelayaa checked-in.

	return s.Repo.UpdateStatus(
		id,
		"checked-in",
	)
}

// =====================================================
// UPDATE STATUS
// =====================================================
//
// Method-kan wuxuu beddelaa booking status.
//
// Status-yada la aqbalayo waxaa lagu hubiyaa
// validBookingStatus().
//
// Waxaa kale oo jira business rules:
//
// - Cancelled booking lama beddeli karo
// - Completed booking lama beddeli karo
// - Haddii status-ku isku mid yahay waxba lama qabanayo
//
// =====================================================

func (s *BookingService) UpdateStatus(
	id int,
	status string,
) error {

	// Booking ID waa inuu sax yahay.

	if id <= 0 {
		return fmt.Errorf("invalid booking id")
	}

	// Status-ka waxaa loo beddelayaa lowercase
	// waxaana laga saaraya spaces-ka.

	status = strings.ToLower(
		strings.TrimSpace(status),
	)

	// Hubi in status-ku yahay mid valid ah.

	if !validBookingStatus(status) {
		return fmt.Errorf(
			"invalid booking status",
		)
	}

	// Booking-ka hadda jira ayaa database-ka laga soo qaadayaa.

	booking, err := s.Repo.GetByID(id)

	if err != nil {
		return err
	}

	// Status-kii hore ayaa la nadiifinayaa.

	currentStatus := strings.ToLower(
		strings.TrimSpace(booking.Status),
	)

	// =================================================
	// CANCELLED RULE
	// =================================================
	//
	// Haddii booking cancelled yahay,
	// status kale looma beddeli karo.

	if currentStatus == "cancelled" &&
		status != "cancelled" {

		return fmt.Errorf(
			"cancelled booking cannot be changed",
		)
	}

	// =================================================
	// COMPLETED RULE
	// =================================================
	//
	// Haddii booking completed yahay,
	// status kale looma beddeli karo.

	if currentStatus == "completed" &&
		status != "completed" {

		return fmt.Errorf(
			"completed booking cannot be changed",
		)
	}

	// Haddii status-ka cusub uu la mid yahay
	// kii hore, wax update ah looma baahna.

	if currentStatus == status {
		return nil
	}

	// Haddii status-ku cusub yahay,
	// Repository ayaa update gareynaya.

	return s.Repo.UpdateStatus(
		id,
		status,
	)
}

// =====================================================
// DELETE
// =====================================================
//
// Method-kan wuxuu tirtiraa booking.
//
// Kahor delete:
//
// 1. Booking ID waa la hubiyaa
// 2. Booking-ka waa la raadiyaa
// 3. Kadib ayaa la delete gareeyaa
//
// =====================================================

func (s *BookingService) DeleteBooking(
	id int,
) error {

	// Booking ID waa inuu sax yahay.

	if id <= 0 {
		return fmt.Errorf("invalid booking id")
	}

	// Marka hore hubi in booking-ku database-ka jiro.

	if _, err := s.Repo.GetByID(id); err != nil {
		return err
	}

	// Haddii booking-ku jiro,
	// Repository ayaa tirtiraya.

	return s.Repo.Delete(id)
}

// =====================================================
// SEARCH
// =====================================================
//
// SearchBookings wuxuu raadinayaa bookings
// iyadoo la isticmaalayo keyword.
//
// Tusaale:
//
// Search by patient name
// Search by phone
// Search by doctor
//
// Search-ka dhabta ah waxaa qabanaya Repository-ga.
//
// =====================================================

func (s *BookingService) SearchBookings(
	key string,
) ([]models.Booking, error) {

	// Keyword-ka spaces-ka ayaa laga saarayaa.

	key = strings.TrimSpace(key)

	// Keyword waa inuu jiraa.

	if key == "" {
		return nil, fmt.Errorf(
			"search keyword is required",
		)
	}

	// Keyword-ka Repository ayaa loo dirayaa
	// si database looga raadiyo.

	return s.Repo.Search(key)
}

// =====================================================
// VALID STATUS
// =====================================================
//
// Function-kan wuxuu hubinayaa in booking status-ku
// yahay mid system-ku aqbalayo.
//
// Status-yada valid-ka ah:
//
// pending
// confirmed
// checked-in
// completed
// cancelled
//
// =====================================================

func validBookingStatus(
	status string,
) bool {

	// Status-ka waxaa loo beddelayaa lowercase
	// waxaana laga saaraya spaces-ka.

	switch strings.ToLower(
		strings.TrimSpace(status),
	) {

	// Haddii status-ku ka mid yahay kuwaan,
	// waa valid.

	case "pending",
		"confirmed",
		"checked-in",
		"completed",
		"cancelled":

		return true

	// Haddii uusan ka mid ahayn,
	// waa invalid.

	default:
		return false
	}
}

// =====================================================
// PARSE APPOINTMENT TIME
// =====================================================
//
// Function-kan wuxuu string appointment time ah
// u beddelayaa time.Time.
//
// Sababta loo sameeyay function gaar ah waa in
// API-gu uu aqbali karo formats kala duwan.
//
// Formats la aqbalayo:
//
// 2006-01-02T15:04
// 2006-01-02T15:04:05
// RFC3339
// 2006-01-02 15:04
// 2006-01-02 15:04:05
//
// =====================================================

func parseAppointmentTime(
	value string,
) (time.Time, error) {

	// Spaces-ka laga saarayo input-ka.

	value = strings.TrimSpace(value)

	// Haddii value madhan yahay,
	// appointment time lama helin.

	if value == "" {
		return time.Time{}, fmt.Errorf(
			"appointment time is required",
		)
	}

	// =================================================
	// SUPPORTED TIME FORMATS
	// =================================================
	//
	// formats waa list ay ku jiraan
	// qaababka waqtiga la aqbalayo.

	formats := []string{
		"2006-01-02T15:04",
		"2006-01-02T15:04:05",
		time.RFC3339,
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
	}

	// Mid kasta oo ka mid ah formats-ka ayaa la isku dayayaa.

	for _, format := range formats {

		// String-ka waxaa lagu parse-gareynayaa
		// format-ka hadda la isku dayayo.

		parsed, err := time.Parse(
			format,
			value,
		)

		// Haddii parsing-ku successful yahay,
		// waqtiga ayaa isla markiiba la celinayaa.

		if err == nil {
			return parsed, nil
		}
	}

	// Haddii dhammaan formats-ku fashilmaan,
	// waxaa la celinayaa invalid format error.

	return time.Time{}, fmt.Errorf(
		"invalid appointment time format: %s",
		value,
	)
}

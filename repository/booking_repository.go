package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	config "clinic-system/infra"
	"clinic-system/models"
)

// =====================================================
// BOOKING REPOSITORY
// =====================================================
//
// BookingRepository waa qaybta si toos ah ula shaqaysa
// database-ka ee Booking.
//
// Flow:
//
// Handler
//    ↓
// BookingService
//    ↓
// BookingRepository
//    ↓
// config.DB
//    ↓
// PostgreSQL
//
// Repository-kan wuxuu qabanayaa:
//
// - SELECT
// - INSERT
// - UPDATE
// - DELETE
// - Transaction
//
// Handler iyo Service ma qoraan SQL.
// Repository ayaa mas'uul ka ah database operations.
//
// =====================================================

type BookingRepository struct{}

// =====================================================
// CHECK DOCTOR AVAILABILITY
// =====================================================
//
// Method-kan wuxuu hubinayaa haddii Doctor-ku
// horey ugu leeyahay booking isla waqtigaas.
//
// Haddii booking jiro:
// true
//
// Haddii booking uusan jirin:
// false
//
// Cancelled iyo completed bookings lama tixgelinayo
// marka la hubinayo availability.
//
// =====================================================

func (r BookingRepository) IsDoctorBooked(
	doctorID int,
	appointmentTime time.Time,
) (bool, error) {

	// Hubinta Doctor ID.
	if doctorID <= 0 {
		return false, fmt.Errorf("invalid doctor id")
	}

	// exists wuxuu kaydinayaa natiijada
	// SELECT EXISTS.
	var exists bool

	// QueryRow wuxuu database-ka ka soo qaadanayaa
	// hal result.
	err := config.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM bookings
			WHERE doctor_id = $1
			  AND appointment_time = $2
			  AND status NOT IN ('cancelled', 'completed')
		)
	`,
		doctorID,
		appointmentTime,
	).Scan(&exists)

	// Haddii database error dhaco.
	if err != nil {
		return false, fmt.Errorf(
			"check doctor availability failed: %w",
			err,
		)
	}

	// true ama false ayaa loo celinayaa Service-ka.
	return exists, nil
}

// =====================================================
// CREATE BOOKING
// POST /bookings
// =====================================================
//
// Method-kan wuxuu database-ka ku abuurayaa
// Booking cusub.
//
// Fields:
//
// - Doctor
// - Patient Name
// - Patient Phone
// - Appointment Time
// - Reason
// - Status
//
// INSERT INTO = xog cusub database-ka gelinaya.
//
// =====================================================

func (r BookingRepository) CreateBooking(
	b *models.Booking,
) error {

	// Booking waa inuu jiraa.
	if b == nil {
		return fmt.Errorf("booking is required")
	}

	// =================================================
	// VALIDATE DOCTOR
	// =================================================

	if b.DoctorID <= 0 {
		return fmt.Errorf("doctor id is required")
	}

	// =================================================
	// VALIDATE PATIENT NAME
	// =================================================

	// TrimSpace wuxuu ka saaraya spaces-ka
	// bilowga iyo dhammaadka magaca.
	b.PatientName = strings.TrimSpace(b.PatientName)

	if b.PatientName == "" {
		return fmt.Errorf("patient name is required")
	}

	// =================================================
	// VALIDATE PATIENT PHONE
	// =================================================

	b.PatientPhone = strings.TrimSpace(b.PatientPhone)

	if b.PatientPhone == "" {
		return fmt.Errorf("patient phone is required")
	}

	// =================================================
	// VALIDATE APPOINTMENT
	// =================================================

	// IsZero wuxuu hubinayaa in waqtiga
	// appointment-ka la siiyay iyo in kale.
	if b.AppointmentTime.IsZero() {
		return fmt.Errorf("appointment time is required")
	}

	// =================================================
	// REASON
	// =================================================

	b.Reason = strings.TrimSpace(b.Reason)

	// =================================================
	// DEFAULT STATUS
	// =================================================

	// Status-ka waxaa loo beddelayaa lowercase
	// waxaana laga saaraya spaces.
	b.Status = strings.ToLower(
		strings.TrimSpace(b.Status),
	)

	// Haddii status aan la siin,
	// default wuxuu noqonayaa pending.
	if b.Status == "" {
		b.Status = "pending"
	}

	// =================================================
	// INSERT
	// =================================================
	//
	// Booking-ka ayaa hadda database-ka lagu
	// gelinayaa.
	//
	// RETURNING id, created_at
	// wuxuu PostgreSQL ka soo celinayaa
	// ID-ga iyo created_at-ka record-ka cusub.
	//
	// =================================================

	err := config.DB.QueryRow(`
		INSERT INTO bookings (
			doctor_id,
			patient_name,
			patient_phone,
			appointment_time,
			reason,
			status
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6
		)
		RETURNING id, created_at
	`,
		b.DoctorID,
		b.PatientName,
		b.PatientPhone,
		b.AppointmentTime,
		b.Reason,
		b.Status,
	).Scan(
		&b.ID,
		&b.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf(
			"create booking failed: %w",
			err,
		)
	}

	return nil
}

// =====================================================
// GET ALL BOOKINGS
// GET /bookings
// =====================================================
//
// Dhammaan bookings-ka ayuu database-ka
// ka soo qaadanayaa.
//
// =====================================================

func (r BookingRepository) GetAll() ([]models.Booking, error) {

	// Query wuxuu soo celinayaa rows badan.
	rows, err := config.DB.Query(`
		SELECT
			id,
			COALESCE(patient_id, 0),
			COALESCE(doctor_id, 0),
			COALESCE(patient_name, ''),
			COALESCE(patient_phone, ''),
			appointment_time,
			COALESCE(reason, ''),
			COALESCE(status, 'pending'),
			created_at
		FROM bookings
		ORDER BY appointment_time DESC, id DESC
	`)

	if err != nil {
		return nil, fmt.Errorf(
			"get all bookings failed: %w",
			err,
		)
	}

	// rows waa in la xirtaa marka shaqadu dhammaato.
	defer rows.Close()

	// scanBookings wuxuu rows-ka u beddelayaa
	// []models.Booking.
	return scanBookings(rows)
}

// =====================================================
// GET BOOKINGS BY DOCTOR
// GET /bookings?doctor_id=123
// =====================================================
//
// Doctor ID ayaa lagu raadinayaa bookings-kiisa.
//
// =====================================================

func (r BookingRepository) GetByDoctor(
	doctorID int,
) ([]models.Booking, error) {

	// Hubinta Doctor ID.
	if doctorID <= 0 {
		return nil, fmt.Errorf("invalid doctor id")
	}

	// Doctor ID-ga ayaa query-ga lagu siinayaa.
	rows, err := config.DB.Query(`
		SELECT
			id,
			COALESCE(patient_id, 0),
			COALESCE(doctor_id, 0),
			COALESCE(patient_name, ''),
			COALESCE(patient_phone, ''),
			appointment_time,
			COALESCE(reason, ''),
			COALESCE(status, 'pending'),
			created_at
		FROM bookings
		WHERE doctor_id = $1
		ORDER BY appointment_time DESC, id DESC
	`,
		doctorID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"get doctor bookings failed: %w",
			err,
		)
	}

	defer rows.Close()

	// Rows-ka waxaa loo beddelayaa
	// list of Booking.
	return scanBookings(rows)
}

// =====================================================
// GET BOOKINGS BY USER ID
// =====================================================
//
// Relationship-ka database-ka:
//
// users.id
//    ↓
// doctors.user_id
//    ↓
// bookings.doctor_id
//
// Sidaas darteed user ID waxaa lagu raadinayaa
// Doctor-ka uu leeyahay, kadibna bookings-ka
// Doctor-kaas.
//
// GET /doctors/bookings
//
// =====================================================

func (r BookingRepository) GetByUserID(
	userID int,
) ([]models.Booking, error) {

	// Hubinta User ID.
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user id")
	}

	// INNER JOIN:
	//
	// bookings → doctors
	//
	// Waxaa la isku xirayaa:
	//
	// d.id = b.doctor_id
	//
	// kadib waxaa la raadinayaa:
	//
	// d.user_id = userID
	//
	rows, err := config.DB.Query(`
		SELECT
			b.id,
			COALESCE(b.patient_id, 0),
			COALESCE(b.doctor_id, 0),
			COALESCE(b.patient_name, ''),
			COALESCE(b.patient_phone, ''),
			b.appointment_time,
			COALESCE(b.reason, ''),
			COALESCE(b.status, 'pending'),
			b.created_at
		FROM bookings b
		INNER JOIN doctors d
			ON d.id = b.doctor_id
		WHERE d.user_id = $1
		ORDER BY b.appointment_time DESC, b.id DESC
	`,
		userID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"get bookings by user id failed: %w",
			err,
		)
	}

	defer rows.Close()

	return scanBookings(rows)
}

// =====================================================
// GET BOOKING BY ID
// GET /bookings/:id
// =====================================================
//
// Booking ID gaar ah ayaa database-ka laga
// soo raadinayaa.
//
// =====================================================

func (r BookingRepository) GetByID(
	id int,
) (*models.Booking, error) {

	// Hubinta Booking ID.
	if id <= 0 {
		return nil, fmt.Errorf("invalid booking id")
	}

	var b models.Booking

	// QueryRow wuxuu soo qaadanayaa hal booking.
	err := config.DB.QueryRow(`
		SELECT
			id,
			COALESCE(patient_id, 0),
			COALESCE(doctor_id, 0),
			COALESCE(patient_name, ''),
			COALESCE(patient_phone, ''),
			appointment_time,
			COALESCE(reason, ''),
			COALESCE(status, 'pending'),
			created_at
		FROM bookings
		WHERE id = $1
	`,
		id,
	).Scan(
		&b.ID,
		&b.PatientID,
		&b.DoctorID,
		&b.PatientName,
		&b.PatientPhone,
		&b.AppointmentTime,
		&b.Reason,
		&b.Status,
		&b.CreatedAt,
	)

	// Haddii booking-ka aan la helin.
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("booking not found")
	}

	// Haddii database error kale dhaco.
	if err != nil {
		return nil, fmt.Errorf(
			"get booking failed: %w",
			err,
		)
	}

	return &b, nil
}

// =====================================================
// GET BOOKING + PATIENT + DOCTOR
// GET /bookings/:id/patient-doctor
// =====================================================
//
// Method-kan wuxuu hal mar soo qaadanayaa:
//
// Booking
// Patient information
// Doctor information
//
// LEFT JOIN doctors ayaa loo isticmaalayaa si
// booking-ku u sii muuqdo xitaa haddii doctor
// record-kiisu uusan jirin.
//
// =====================================================

func (r BookingRepository) GetBookingPatientDoctor(
	id int,
) (interface{}, error) {

	if id <= 0 {
		return nil, fmt.Errorf("invalid booking id")
	}

	// Anonymous struct:
	//
	// Waa struct gudaha method-kan oo keliya
	// loo isticmaalayo result-ka query-ga.
	var result struct {
		BookingID       int       `json:"booking_id"`
		PatientID       int       `json:"patient_id"`
		DoctorID        int       `json:"doctor_id"`
		PatientName     string    `json:"patient_name"`
		PatientPhone    string    `json:"patient_phone"`
		DoctorName      string    `json:"doctor_name"`
		DoctorPhone     string    `json:"doctor_phone"`
		Specialization  string    `json:"specialization"`
		AppointmentTime time.Time `json:"appointment_time"`
		Reason          string    `json:"reason"`
		Status          string    `json:"status"`
		CreatedAt       time.Time `json:"created_at"`
	}

	err := config.DB.QueryRow(`
		SELECT
			b.id,
			COALESCE(b.patient_id, 0),
			COALESCE(b.doctor_id, 0),
			COALESCE(b.patient_name, ''),
			COALESCE(b.patient_phone, ''),
			COALESCE(d.name, ''),
			COALESCE(d.phone, ''),
			COALESCE(d.specialization, ''),
			b.appointment_time,
			COALESCE(b.reason, ''),
			COALESCE(b.status, 'pending'),
			b.created_at
		FROM bookings b
		LEFT JOIN doctors d
			ON d.id = b.doctor_id
		WHERE b.id = $1
	`,
		id,
	).Scan(
		&result.BookingID,
		&result.PatientID,
		&result.DoctorID,
		&result.PatientName,
		&result.PatientPhone,
		&result.DoctorName,
		&result.DoctorPhone,
		&result.Specialization,
		&result.AppointmentTime,
		&result.Reason,
		&result.Status,
		&result.CreatedAt,
	)

	// Booking lama helin.
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("booking not found")
	}

	// Database error.
	if err != nil {
		return nil, fmt.Errorf(
			"get booking patient doctor failed: %w",
			err,
		)
	}

	return result, nil
}

// =====================================================
// UPDATE BOOKING
// PUT /bookings/:id
// =====================================================
//
// Booking horey u jiray ayaa database-ka
// lagu cusboonaysiinayaa.
//
// UPDATE = record horey u jiray wax ka beddel.
//
// =====================================================

func (r BookingRepository) UpdateBooking(
	b *models.Booking,
) error {

	if b == nil {
		return fmt.Errorf("booking is required")
	}

	// Booking ID waa required.
	if b.ID <= 0 {
		return fmt.Errorf("booking id is required")
	}

	// =================================================
	// DOCTOR
	// =================================================

	if b.DoctorID <= 0 {
		return fmt.Errorf("doctor id is required")
	}

	// =================================================
	// PATIENT NAME
	// =================================================

	b.PatientName = strings.TrimSpace(b.PatientName)

	if b.PatientName == "" {
		return fmt.Errorf("patient name is required")
	}

	// =================================================
	// PATIENT PHONE
	// =================================================

	b.PatientPhone = strings.TrimSpace(b.PatientPhone)

	if b.PatientPhone == "" {
		return fmt.Errorf("patient phone is required")
	}

	// =================================================
	// APPOINTMENT
	// =================================================

	if b.AppointmentTime.IsZero() {
		return fmt.Errorf("appointment time is required")
	}

	// =================================================
	// REASON
	// =================================================

	b.Reason = strings.TrimSpace(b.Reason)

	// =================================================
	// STATUS
	// =================================================

	b.Status = strings.ToLower(
		strings.TrimSpace(b.Status),
	)

	// Default status.
	if b.Status == "" {
		b.Status = "pending"
	}

	// =================================================
	// UPDATE DATABASE
	// =================================================

	result, err := config.DB.Exec(`
		UPDATE bookings
		SET
			doctor_id = $1,
			patient_name = $2,
			patient_phone = $3,
			appointment_time = $4,
			reason = $5,
			status = $6
		WHERE id = $7
	`,
		b.DoctorID,
		b.PatientName,
		b.PatientPhone,
		b.AppointmentTime,
		b.Reason,
		b.Status,
		b.ID,
	)

	if err != nil {
		return fmt.Errorf(
			"update booking failed: %w",
			err,
		)
	}

	// RowsAffected wuxuu sheegayaa inta record
	// la update-gareeyay.
	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf(
			"get updated rows count failed: %w",
			err,
		)
	}

	// Haddii 0 rows la update-gareeyay,
	// booking-ka lama helin.
	if affected == 0 {
		return fmt.Errorf("booking not found")
	}

	return nil
}

// =====================================================
// UPDATE BOOKING STATUS
// PATCH /bookings/:id/status
// =====================================================
//
// Kaliya status-ka booking-ka ayaa la beddelayaa.
//
// Tusaale:
//
// pending
// confirmed
// checked-in
// completed
// cancelled
//
// =====================================================

func (r BookingRepository) UpdateStatus(
	id int,
	status string,
) error {

	if id <= 0 {
		return fmt.Errorf("invalid booking id")
	}

	// Status-ka lowercase ayaa laga dhigayaa
	// spaces-na waa laga saarayaa.
	status = strings.ToLower(
		strings.TrimSpace(status),
	)

	if status == "" {
		return fmt.Errorf("booking status is required")
	}

	// Database-ka status-ka ayaa la update-gareynayaa.
	result, err := config.DB.Exec(`
		UPDATE bookings
		SET status = $1
		WHERE id = $2
	`,
		status,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"update booking status failed: %w",
			err,
		)
	}

	// Hubinta record-ka la update-gareeyay.
	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf(
			"get updated status rows count failed: %w",
			err,
		)
	}

	if affected == 0 {
		return fmt.Errorf("booking not found")
	}

	return nil
}

// =====================================================
// DELETE BOOKING
// =====================================================
//
// Booking waxaa lala tirtirayaa xogaha ku xiran.
//
// Delete order:
//
// 1. lab_results
// 2. lab_requests
// 3. prescriptions
// 4. payments
// 5. booking
//
// Waxaa loo isticmaalayaa TRANSACTION.
//
// Sababta:
// Haddii mid ka mid ah delete-yada uu failure noqdo,
// dhammaan transaction-ka waa rollback-gareyn karaa.
//
// =====================================================

func (r BookingRepository) Delete(
	id int,
) error {

	if id <= 0 {
		return fmt.Errorf("invalid booking id")
	}

	// =================================================
	// BEGIN TRANSACTION
	// =================================================
	//
	// Transaction wuxuu isku xirayaa dhammaan
	// delete operations-ka.
	//
	// =================================================

	tx, err := config.DB.Begin()

	if err != nil {
		return fmt.Errorf(
			"begin delete booking transaction failed: %w",
			err,
		)
	}

	// Haddii function-ku error ku dhammaado,
	// Rollback ayaa isku dayaya inuu cancel-gareeyo
	// transaction-ka.
	defer tx.Rollback()

	// =================================================
	// CHECK BOOKING
	// =================================================
	//
	// Marka hore hubi booking-ku inuu jiro.
	//
	// =================================================

	var exists bool

	err = tx.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM bookings
			WHERE id = $1
		)
	`,
		id,
	).Scan(&exists)

	if err != nil {
		return fmt.Errorf(
			"check booking before delete failed: %w",
			err,
		)
	}

	if !exists {
		return fmt.Errorf("booking not found")
	}

	// =================================================
	// DELETE LAB RESULTS
	// =================================================
	//
	// Lab results waxay ku xiran yihiin
	// lab_requests.
	//
	// Marka hore lab_results ayaa la tirtirayaa.
	//
	// =================================================

	_, err = tx.Exec(`
		DELETE FROM lab_results
		WHERE lab_request_id IN (
			SELECT id
			FROM lab_requests
			WHERE booking_id = $1
		)
	`,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"delete lab results failed: %w",
			err,
		)
	}

	// =================================================
	// DELETE LAB REQUESTS
	// =================================================

	_, err = tx.Exec(`
		DELETE FROM lab_requests
		WHERE booking_id = $1
	`,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"delete lab requests failed: %w",
			err,
		)
	}

	// =================================================
	// DELETE PRESCRIPTIONS
	// =================================================

	_, err = tx.Exec(`
		DELETE FROM prescriptions
		WHERE booking_id = $1
	`,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"delete prescriptions failed: %w",
			err,
		)
	}

	// =================================================
	// DELETE PAYMENTS
	// =================================================

	_, err = tx.Exec(`
		DELETE FROM payments
		WHERE booking_id = $1
	`,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"delete payments failed: %w",
			err,
		)
	}

	// =================================================
	// DELETE BOOKING
	// =================================================

	result, err := tx.Exec(`
		DELETE FROM bookings
		WHERE id = $1
	`,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"delete booking failed: %w",
			err,
		)
	}

	// Hubinta booking-ka la tirtiray.
	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf(
			"get deleted rows count failed: %w",
			err,
		)
	}

	if affected == 0 {
		return fmt.Errorf("booking not found")
	}

	// =================================================
	// COMMIT
	// =================================================
	//
	// Haddii dhammaan DELETE operations-ku
	// successful noqdaan, transaction-ka
	// waa la commit-gareynayaa.
	//
	// =================================================

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"commit delete booking failed: %w",
			err,
		)
	}

	return nil
}

// =====================================================
// SEARCH BOOKINGS
// GET /bookings/search?search=Ahmed
// =====================================================
//
// Search wuxuu ka raadinayaa:
//
// - Patient name
// - Patient phone
// - Booking ID
//
// ILIKE wuxuu PostgreSQL ka sameeyaa
// case-insensitive search.
//
// Tusaale:
//
// Ahmed
// ahmed
// AHMED
//
// dhammaantood way heli karaan Ahmed.
//
// =====================================================

func (r BookingRepository) Search(
	key string,
) ([]models.Booking, error) {

	// Spaces-ka waa laga saaraya.
	key = strings.TrimSpace(key)

	// Search keyword waa required.
	if key == "" {
		return nil, fmt.Errorf(
			"search keyword is required",
		)
	}

	// =================================================
	// SEARCH QUERY
	// =================================================

	rows, err := config.DB.Query(`
		SELECT
			id,
			COALESCE(patient_id, 0),
			COALESCE(doctor_id, 0),
			COALESCE(patient_name, ''),
			COALESCE(patient_phone, ''),
			appointment_time,
			COALESCE(reason, ''),
			COALESCE(status, 'pending'),
			created_at
		FROM bookings
		WHERE
			COALESCE(patient_name, '') ILIKE '%' || $1 || '%'
			OR COALESCE(patient_phone, '') ILIKE '%' || $1 || '%'
			OR CAST(id AS TEXT) ILIKE '%' || $1 || '%'
		ORDER BY appointment_time DESC, id DESC
	`,
		key,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"search bookings failed: %w",
			err,
		)
	}

	defer rows.Close()

	// Rows-ka waxaa loo beddelayaa
	// []models.Booking.
	return scanBookings(rows)
}

// =====================================================
// SCAN BOOKINGS
// =====================================================
//
// Helper function-kan wuxuu database rows-ka
// u beddelayaa:
//
// []models.Booking
//
// Waxaa isticmaala:
//
// GetAll()
// GetByDoctor()
// GetByUserID()
// Search()
//
// Si aan method kasta ugu qorin rows.Scan()
// isku mid ah marar badan.
//
// =====================================================

func scanBookings(
	rows *sql.Rows,
) ([]models.Booking, error) {

	// Empty slice ayaa la abuurtay.
	bookings := make([]models.Booking, 0)

	// =================================================
	// LOOP THROUGH DATABASE ROWS
	// =================================================
	//
	// rows.Next() wuxuu u gudbayaa row-ga xiga.
	//
	// =================================================

	for rows.Next() {

		var b models.Booking

		// =================================================
		// SCAN DATABASE DATA
		// =================================================
		//
		// Database columns ayaa lagu kaydinayaa
		// fields-ka models.Booking.
		//
		err := rows.Scan(
			&b.ID,
			&b.PatientID,
			&b.DoctorID,
			&b.PatientName,
			&b.PatientPhone,
			&b.AppointmentTime,
			&b.Reason,
			&b.Status,
			&b.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"scan booking failed: %w",
				err,
			)
		}

		// Booking-ka hadda la scan-gareeyay
		// slice-ka ayaa lagu darayaa.
		bookings = append(
			bookings,
			b,
		)
	}

	// =================================================
	// CHECK ROWS ERROR
	// =================================================
	//
	// Mararka qaar error wuxuu dhici karaa
	// inta rows-ka la dhex marayo.
	//
	// rows.Err() ayaa hubinaya taas.
	//
	// =================================================

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate bookings failed: %w",
			err,
		)
	}

	// Dhammaan bookings-ka ayaa la celinayaa.
	return bookings, nil
}

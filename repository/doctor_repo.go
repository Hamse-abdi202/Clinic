package repository

import (
	"clinic-system/models"
	"database/sql"
	"errors"
)

// =====================================================
// DOCTOR REPOSITORY
// =====================================================
//
// Repository-ku waa layer-ka si toos ah ula shaqeeya Database-ka.
//
// Shaqooyinka Repository-ga waxaa ka mid ah:
// 1. SQL queries
// 2. INSERT / SELECT
// 3. Database operations
// 4. Rows.Scan()
// 5. Database errors handling
//
// Repository-ku MA qabto:
//
// ❌ Gin
// ❌ HTTP
// ❌ JSON
// ❌ Business logic
//
// Validation-ka ugu weyn iyo business rules-ka waxaa qabta Service.
//
// Flow-ka system-ka:
//
// Client
//    ↓
// Router
//    ↓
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
// Tusaale:
//
// Handler:
// "Doctor cusub ayaa la sameynayaa"
//
//      ↓
//
// Service:
// "Name, specialization iyo phone ma sax yihiin?"
//
//      ↓
//
// Repository:
// "INSERT INTO doctors ..."
//
//      ↓
//
// PostgreSQL:
// Doctor-ka ayaa database-ka lagu kaydinayaa.
//
// =====================================================

// =====================================================
// INTERFACE
// =====================================================
//
// DoctorRepository interface wuxuu qeexayaa methods-ka
// Doctor Repository uu leeyahay.
//
// Service-ku wuxuu isticmaali karaa interface-kan halkii
// uu si toos ah ugu xirnaan lahaa implementation-ka.
//
// Tusaale:
//
// DoctorService
//      ↓
// DoctorRepository
//
// Interface-ku wuxuu leeyahay methods-kan:
//
// 1. CreateDoctor
// 2. GetDoctors
// 3. GetDoctorByName
// 4. GetDoctorDashboard
// 5. GetDoctorStats
// 6. GetDoctorBookings
//
// =====================================================

type DoctorRepository interface {

	// CreateDoctor:
	// Doctor cusub ayuu database-ka gelinayaa.
	//
	// doctor *models.Doctor:
	// Waa object-ka doctor-ka la abuurayo.
	//
	// error:
	// Haddii database operation-ku fashilmo,
	// error ayaa la soo celinayaa.
	CreateDoctor(
		doctor *models.Doctor,
	) error

	// GetDoctors:
	// Dhammaan doctors-ka ayuu database-ka kasoo akhrinayaa.
	GetDoctors() (
		[]models.Doctor,
		error,
	)

	// GetDoctorByName:
	// Doctor ayuu ku raadinayaa magaca.
	GetDoctorByName(
		name string,
	) (*models.Doctor, error)

	// GetDoctorDashboard:
	// Dashboard-ka doctor-ka ayuu database-ka kasoo
	// keenayaa.
	//
	// Tusaale:
	// - Tirada patients-ka
	// - Tirada bookings-ka
	GetDoctorDashboard(
		doctorID int,
	) (*models.DoctorDashboard, error)

	// GetDoctorStats:
	// Statistics-ka doctor-ka ayuu kasoo keenayaa database-ka.
	GetDoctorStats(
		doctorID int,
	) (*models.DoctorStats, error)

	// GetDoctorBookings:
	// Bookings-ka doctor gaar ah ayuu kasoo keenayaa database-ka.
	GetDoctorBookings(
		doctorID int,
	) ([]models.Booking, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// doctorRepository waa implementation-ka interface-ka
// DoctorRepository.
//
// db *sql.DB:
// Waa connection-ka database-ka.
//
// database/sql ayaa loo isticmaalaa in SQL queries
// loogu diro PostgreSQL.
//
// =====================================================

type doctorRepository struct {

	// db wuxuu hayaa database connection-ka.
	//
	// Repository kasta oo database la shaqeynaya wuxuu
	// isticmaali karaa db-kan.
	db *sql.DB
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewDoctorRepository wuxuu abuuraa Doctor Repository.
//
// Waxaa loo soo diraa:
//
// db *sql.DB
//
// Kadib wuxuu sameynayaa:
//
// &doctorRepository{
//     db: db,
// }
//
// Tani waxay ka dhigan tahay in repository-ga loo dhiibay
// database connection-ka uu isticmaali doono.
//
// Flow:
//
// infra.ConnectDB()
//       ↓
// *sql.DB
//       ↓
// NewDoctorRepository(db)
//       ↓
// DoctorRepository
//
// =====================================================

func NewDoctorRepository(
	db *sql.DB,
) DoctorRepository {

	return &doctorRepository{
		db: db,
	}
}

// =====================================================
// CREATE DOCTOR
// =====================================================
//
// Method-kan wuxuu Doctor cusub ku kaydinayaa database-ka.
//
// Flow:
//
// Service
//   ↓
// CreateDoctor()
//   ↓
// INSERT INTO doctors
//   ↓
// PostgreSQL
//
// =====================================================

func (r *doctorRepository) CreateDoctor(
	doctor *models.Doctor,
) error {

	// SQL query-ga lagu gelinayo doctor-ka.
	//
	// $1 = doctor.Name
	// $2 = doctor.Specialization
	// $3 = doctor.Phone
	//
	// RETURNING id:
	// PostgreSQL wuxuu soo celinayaa ID-ga cusub ee doctor-ka.
	query := `
		INSERT INTO doctors (
			name,
			specialization,
			phone
		)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	// QueryRow wuxuu database-ka u diraa INSERT query-ga.
	//
	// Kadib Scan() wuxuu qabtaa ID-ga uu database-ku
	// soo celiyay.
	err := r.db.QueryRow(
		query,
		doctor.Name,
		doctor.Specialization,
		doctor.Phone,
	).Scan(
		&doctor.ID,
	)

	// Haddii database error dhaco,
	// error-ka ayaa Service-ka loo gudbinayaa.
	if err != nil {
		return err
	}

	// Haddii wax walba sax yihiin,
	// nil = error ma jiro.
	return nil
}

// =====================================================
// GET ALL DOCTORS
// =====================================================
//
// Method-kan wuxuu database-ka kasoo akhrinayaa
// dhammaan doctors-ka.
//
// SQL:
//
// SELECT
//      id,
//      name,
//      specialization,
//      phone
// FROM doctors
//
// ORDER BY id DESC
//
// DESC waxay ka dhigan tahay:
// Doctor-ka ugu dambeeyay marka hore.
//
// =====================================================

func (r *doctorRepository) GetDoctors() (
	[]models.Doctor,
	error,
) {

	// SQL query-ga lagu soo qaadanayo doctors-ka.
	query := `
		SELECT
			id,
			name,
			specialization,
			phone
		FROM doctors
		ORDER BY id DESC
	`

	// Query wuxuu database-ka ka soo qaadanayaa rows badan.
	rows, err := r.db.Query(query)

	// Haddii query-gu fashilmo,
	// error ayaa la soo celinayaa.
	if err != nil {
		return nil, err
	}

	// Marka method-ku dhamaado,
	// rows waa in la xiraa.
	defer rows.Close()

	// Slice madhan ayaa loo diyaarinayaa doctors-ka.
	//
	// []models.Doctor:
	// Waa list ay ku jiraan Doctor objects.
	doctors := make(
		[]models.Doctor,
		0,
	)

	// rows.Next() wuxuu u socdaa row kasta oo database-ka
	// kasoo baxay.
	for rows.Next() {

		// Doctor object cusub ayaa loo diyaarinayaa
		// row-ga hadda la akhrinayo.
		var doctor models.Doctor

		// Scan wuxuu values-ka database-ka gelinayaa
		// fields-ka Doctor model-ka.
		//
		// Database:
		// id
		// name
		// specialization
		// phone
		//
		// Model:
		// doctor.ID
		// doctor.Name
		// doctor.Specialization
		// doctor.Phone
		err := rows.Scan(
			&doctor.ID,
			&doctor.Name,
			&doctor.Specialization,
			&doctor.Phone,
		)

		// Haddii Scan error dhaco,
		// process-ka waa la joojinayaa.
		if err != nil {
			return nil, err
		}

		// Doctor-ka la scan-gareeyay ayaa lagu darayaa
		// slice-ka doctors.
		doctors = append(
			doctors,
			doctor,
		)
	}

	// Hubin kale ayaa lagu sameynayaa rows.
	//
	// Mararka qaar error wuxuu dhici karaa inta
	// rows-ka la dhex socdo.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Dhammaan doctors-ka ayaa loo celinayaa Service-ka.
	return doctors, nil
}

// =====================================================
// GET DOCTOR BY NAME
// =====================================================
//
// Method-kan wuxuu doctor ku raadinayaa NAME.
//
// Tusaale:
//
// GET /doctors/name?name=Ahmed
//
// SQL:
//
// WHERE name = $1
//
// $1 = name
//
// =====================================================

func (r *doctorRepository) GetDoctorByName(
	name string,
) (*models.Doctor, error) {

	// SQL query-ga doctor magaca lagu raadinayo.
	query := `
		SELECT
			id,
			name,
			specialization,
			phone
		FROM doctors
		WHERE name = $1
	`

	// Doctor object ayaa loo diyaarinayaa
	// xogta database-ka.
	var doctor models.Doctor

	// QueryRow wuxuu filayaa hal row.
	//
	// Scan wuxuu database values-ka gelinayaa
	// Doctor model-ka.
	err := r.db.QueryRow(
		query,
		name,
	).Scan(
		&doctor.ID,
		&doctor.Name,
		&doctor.Specialization,
		&doctor.Phone,
	)

	// Haddii error dhaco:
	if err != nil {

		// sql.ErrNoRows wuxuu ka dhigan yahay:
		// Database-ka doctor-ka lama helin.
		if errors.Is(err, sql.ErrNoRows) {

			// Error cad ayaa Service-ka loo dirayaa.
			return nil, errors.New(
				"doctor not found",
			)
		}

		// Haddii uu yahay error kale oo database ah,
		// error-kaas ayaa la celinayaa.
		return nil, err
	}

	// Haddii doctor-ka la helay,
	// pointer-kiisa ayaa la celinayaa.
	return &doctor, nil
}

// =====================================================
// GET DOCTOR DASHBOARD
// =====================================================
//
// Method-kan wuxuu soo qaadayaa dashboard information
// oo ku saabsan doctor gaar ah.
//
// Waxaa la tirinayaa:
//
// 1. Patients-ka doctor-ka
// 2. Bookings-ka doctor-ka
//
// COUNT(DISTINCT p.id)
//     ↓
// Tirada patients-ka
//
// COUNT(DISTINCT b.id)
//     ↓
// Tirada bookings-ka
//
// LEFT JOIN:
// Waxaa la hubinayaa in doctor-ka la heli karo
// xitaa haddii uusan patient ama booking lahayn.
//
// =====================================================

func (r *doctorRepository) GetDoctorDashboard(
	doctorID int,
) (*models.DoctorDashboard, error) {

	// Dashboard object ayaa loo diyaarinayaa
	// xogta database-ka lagu shubi doono.
	var dashboard models.DoctorDashboard

	// SQL query-ga dashboard-ka.
	query := `
		SELECT
			COUNT(DISTINCT p.id),
			COUNT(DISTINCT b.id)
		FROM doctors d
		LEFT JOIN patients p
			ON p.doctor_id = d.id
		LEFT JOIN bookings b
			ON b.doctor_id = d.id
		WHERE d.id = $1
	`

	// QueryRow wuxuu soo celinayaa hal result.
	//
	// $1 = doctorID
	err := r.db.QueryRow(
		query,
		doctorID,
	).Scan(
		&dashboard.Patients,
		&dashboard.Bookings,
	)

	// Haddii query-ga ama Scan-ku fashilmo,
	// error ayaa la celinayaa.
	if err != nil {
		return nil, err
	}

	// Dashboard-ka ayaa Service-ka loo celinayaa.
	return &dashboard, nil
}

// =====================================================
// GET DOCTOR STATS
// =====================================================
//
// Method-kan wuxuu soo qaadayaa statistics-ka doctor-ka.
//
// Xogta hadda la tirinayo:
//
// - Patients
// - Bookings
//
// Query-ga wuxuu la mid yahay Dashboard-ka.
//
// Farqiga ugu weyn wuxuu yahay object-ka result-ka:
// models.DoctorStats
//
// =====================================================

func (r *doctorRepository) GetDoctorStats(
	doctorID int,
) (*models.DoctorStats, error) {

	// Stats object ayaa loo diyaarinayaa.
	var stats models.DoctorStats

	// SQL query-ga statistics-ka.
	query := `
		SELECT
			COUNT(DISTINCT p.id),
			COUNT(DISTINCT b.id)
		FROM doctors d
		LEFT JOIN patients p
			ON p.doctor_id = d.id
		LEFT JOIN bookings b
			ON b.doctor_id = d.id
		WHERE d.id = $1
	`

	// QueryRow:
	// Hal result ayuu kasoo qaadanayaa database-ka.
	err := r.db.QueryRow(
		query,
		doctorID,
	).Scan(
		&stats.Patients,
		&stats.Bookings,
	)

	// Haddii database error dhaco.
	if err != nil {
		return nil, err
	}

	// Stats-ka ayaa Service-ka loo celinayaa.
	return &stats, nil
}

// =====================================================
// GET DOCTOR BOOKINGS
// =====================================================
//
// Method-kan wuxuu soo qaadayaa bookings-ka
// doctor gaar ah leeyahay.
//
// Tusaale:
//
// doctorID = 5
//
// SQL:
//
// WHERE b.doctor_id = 5
//
// Waxaa la soo celinayaa:
//
// - Booking ID
// - Patient ID
// - Doctor ID
// - Patient Name
// - Patient Phone
// - Appointment Time
// - Reason
// - Status
// - Created At
//
// =====================================================

func (r *doctorRepository) GetDoctorBookings(
	doctorID int,
) ([]models.Booking, error) {

	// SQL query-ga bookings-ka doctor-ka.
	query := `
		SELECT
			b.id,
			b.patient_id,
			b.doctor_id,
			b.patient_name,
			b.patient_phone,
			b.appointment_time,
			b.reason,
			b.status,
			b.created_at
		FROM bookings b
		WHERE b.doctor_id = $1
		ORDER BY b.appointment_time DESC
	`

	// Query wuxuu soo qaadanayaa rows badan.
	//
	// $1 = doctorID
	rows, err := r.db.Query(
		query,
		doctorID,
	)

	// Haddii query-gu fashilmo.
	if err != nil {
		return nil, err
	}

	// Marka method-ku dhamaado,
	// rows waa la xirayaa.
	defer rows.Close()

	// Slice loogu talagalay bookings-ka.
	bookings := make(
		[]models.Booking,
		0,
	)

	// Row kasta ayaa la akhrinayaa.
	for rows.Next() {

		// Booking object cusub.
		var booking models.Booking

		// Database row → Booking model.
		err := rows.Scan(
			&booking.ID,
			&booking.PatientID,
			&booking.DoctorID,
			&booking.PatientName,
			&booking.PatientPhone,
			&booking.AppointmentTime,
			&booking.Reason,
			&booking.Status,
			&booking.CreatedAt,
		)

		// Haddii Scan-ku fashilmo.
		if err != nil {
			return nil, err
		}

		// Booking-ka lagu darayo slice-ka.
		bookings = append(
			bookings,
			booking,
		)
	}

	// Hubinta haddii error dhacay inta rows-ka la
	// dhex socday.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Dhammaan bookings-ka doctor-ka ayaa la celinayaa.
	return bookings, nil
}

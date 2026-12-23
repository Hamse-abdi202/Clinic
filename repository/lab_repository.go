package repository

import (
	"clinic-system/models"
	"database/sql"
	"errors"
)

// =====================================================
// LAB REPOSITORY
// =====================================================
//
// Lab Repository waa layer-ka si toos ah ula shaqeeya
// PostgreSQL database-ka.
//
// Shaqadiisu waa:
//
// 1. INSERT
// 2. SELECT
// 3. UPDATE
// 4. Database queries
// 5. Scan() xogta database-ka
// 6. Database errors handling
//
// Repository-ku MA qabto:
//
// ❌ Gin
// ❌ HTTP
// ❌ JSON
// ❌ HTTP Status Codes
//
// Business logic-ka iyo validation-ka ugu weyn waxaa
// qabta Service.
//
// Flow:
//
// Client
//    ↓
// Router
//    ↓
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
// Lab system-ka flow-giisa:
//
// Lab Request
//     ↓
// PostgreSQL
//     ↓
// Lab Result
//     ↓
// Lab Request Status = completed
//
// =====================================================

// =====================================================
// LAB REPOSITORY INTERFACE
// =====================================================
//
// Interface-kan wuxuu qeexayaa methods-ka uu
// Lab Repository leeyahay.
//
// Service-ku wuxuu la shaqeynayaa interface-kan.
//
// Tusaale:
//
// LabService
//      ↓
// LabRepository
//
// Methods-ka waxaa ka mid ah:
//
// 1. CreateLabRequest
// 2. GetLabRequests
// 3. GetLabRequestByID
// 4. AddLabResult
// 5. GetLabResults
//
// =====================================================

type LabRepository interface {

	// CreateLabRequest:
	// Lab request cusub ayuu database-ka gelinayaa.
	//
	// req:
	// Waa xogta lab request-ka.
	//
	// Returns:
	// LabRequest cusub + error haddii database-ku fashilmo.
	CreateLabRequest(
		req *models.CreateLabRequest,
	) (*models.LabRequest, error)

	// GetLabRequests:
	// Dhammaan lab requests-ka ayuu database-ka kasoo
	// akhrinayaa.
	GetLabRequests() (
		[]models.LabRequest,
		error,
	)

	// GetLabRequestByID:
	// Hal lab request ayuu ku raadinayaa ID.
	GetLabRequestByID(
		id int,
	) (*models.LabRequest, error)

	// AddLabResult:
	// Result cusub ayuu ku darayaa lab request.
	AddLabResult(
		req *models.AddLabResultRequest,
	) (*models.LabResult, error)

	// GetLabResults:
	// Dhammaan lab results-ka ayuu database-ka kasoo
	// akhrinayaa.
	GetLabResults() (
		[]models.LabResult,
		error,
	)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// labRepository waa implementation-ka dhabta ah ee
// LabRepository interface.
//
// db *sql.DB:
// Waa database connection-ka PostgreSQL.
//
// Repository-kan wuxuu SQL queries ku dirayaa
// database-ka isagoo isticmaalaya database/sql.
//
// =====================================================

type labRepository struct {

	// db wuxuu hayaa database connection-ka.
	db *sql.DB
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewLabRepository wuxuu abuuraa Lab Repository.
//
// Waxaa loo soo diraa:
//
// db *sql.DB
//
// Kadib database connection-ka waxaa lagu kaydinayaa
// labRepository.
//
// Flow:
//
// infra.ConnectDB()
//       ↓
// *sql.DB
//       ↓
// NewLabRepository(db)
//       ↓
// LabRepository
//
// =====================================================

func NewLabRepository(
	db *sql.DB,
) LabRepository {

	return &labRepository{
		db: db,
	}
}

// =====================================================
// CREATE LAB REQUEST
// =====================================================
//
// Method-kan wuxuu abuuraa Lab Request cusub.
//
// Tusaale:
//
// Patient → Booking → Doctor → Test
//
// INSERT INTO lab_requests
//
// Status-ka bilowga ah waa:
//
// "pending"
//
// =====================================================

func (r *labRepository) CreateLabRequest(
	req *models.CreateLabRequest,
) (*models.LabRequest, error) {

	// Object cusub oo lagu kaydinayo
	// xogta database-ka laga soo celiyo.
	var labRequest models.LabRequest

	// -------------------------------------------------
	// INSERT LAB REQUEST
	// -------------------------------------------------
	//
	// Database-ka waxaa lagu gelinayaa:
	//
	// booking_id
	// doctor_name
	// patient_name
	// patient_phone
	// test_name
	// status
	//
	// Status-ka si toos ah ayaa loogu siinayaa:
	//
	// 'pending'
	//
	// RETURNING:
	// PostgreSQL wuxuu soo celinayaa xogta cusub
	// kadib marka INSERT la sameeyo.
	err := r.db.QueryRow(`
		INSERT INTO lab_requests (
			booking_id,
			doctor_name,
			patient_name,
			patient_phone,
			test_name,
			status
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			'pending'
		)
		RETURNING
			id,
			booking_id,
			doctor_name,
			patient_name,
			patient_phone,
			test_name,
			status
	`,
		// $1
		req.BookingID,

		// $2
		req.DoctorName,

		// $3
		req.PatientName,

		// $4
		req.PatientPhone,

		// $5
		req.TestName,
	).Scan(
		// Database values → LabRequest model
		&labRequest.ID,
		&labRequest.BookingID,
		&labRequest.DoctorName,
		&labRequest.PatientName,
		&labRequest.PatientPhone,
		&labRequest.TestName,
		&labRequest.Status,
	)

	// Haddii INSERT ama Scan uu error keeno.
	if err != nil {
		return nil, err
	}

	// Lab Request-ka cusub ayaa Service-ka loo celinayaa.
	return &labRequest, nil
}

// =====================================================
// GET LAB REQUESTS
// =====================================================
//
// Method-kan wuxuu database-ka kasoo qaadanayaa
// dhammaan Lab Requests.
//
// ORDER BY id DESC
//
// Taas macnaheedu waa:
//
// Lab Request-ka ugu dambeeyay
//        ↓
// marka hore ayuu soo baxayaa.
//
// =====================================================

func (r *labRepository) GetLabRequests() (
	[]models.LabRequest,
	error,
) {

	// SELECT wuxuu soo qaadanayaa dhammaan
	// xogta muhiimka ah ee Lab Request.
	//
	// COALESCE(status, 'pending'):
	// Haddii status-ku NULL yahay,
	// waxaa loo beddelayaa "pending".
	rows, err := r.db.Query(`
		SELECT
			id,
			booking_id,
			doctor_name,
			patient_name,
			patient_phone,
			test_name,
			COALESCE(status, 'pending')
		FROM lab_requests
		ORDER BY id DESC
	`)

	// Haddii query-gu fashilmo.
	if err != nil {
		return nil, err
	}

	// Marka function-ku dhamaado,
	// database rows-ka waa la xirayaa.
	defer rows.Close()

	// Slice loogu talagalay Lab Requests.
	requests := make(
		[]models.LabRequest,
		0,
	)

	// rows.Next():
	// Row kasta oo database-ka kasoo baxay ayuu
	// mid mid u akhrinayaa.
	for rows.Next() {

		// Object cusub oo LabRequest ah.
		var request models.LabRequest

		// Database row → Go model.
		err := rows.Scan(
			&request.ID,
			&request.BookingID,
			&request.DoctorName,
			&request.PatientName,
			&request.PatientPhone,
			&request.TestName,
			&request.Status,
		)

		// Haddii Scan error dhaco.
		if err != nil {
			return nil, err
		}

		// Request-ka lagu darayo slice-ka.
		requests = append(
			requests,
			request,
		)
	}

	// Hubinta haddii error dhacay inta rows-ka
	// la dhex socday.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Dhammaan Lab Requests-ka ayaa la celinayaa.
	return requests, nil
}

// =====================================================
// GET LAB REQUEST BY ID
// =====================================================
//
// Method-kan wuxuu raadinayaa hal Lab Request
// iyadoo la isticmaalayo ID.
//
// Tusaale:
//
// GET /lab-requests/10
//
// id = 10
//
// SQL:
//
// WHERE id = $1
//
// =====================================================

func (r *labRepository) GetLabRequestByID(
	id int,
) (*models.LabRequest, error) {

	// Object lagu kaydinayo Lab Request-ka.
	var request models.LabRequest

	// QueryRow wuxuu raadinayaa hal row.
	err := r.db.QueryRow(`
		SELECT
			id,
			booking_id,
			doctor_name,
			patient_name,
			patient_phone,
			test_name,
			COALESCE(status, 'pending')
		FROM lab_requests
		WHERE id = $1
	`,
		id,
	).Scan(
		&request.ID,
		&request.BookingID,
		&request.DoctorName,
		&request.PatientName,
		&request.PatientPhone,
		&request.TestName,
		&request.Status,
	)

	// Haddii error dhaco.
	if err != nil {

		// sql.ErrNoRows:
		// Wax row ah lama helin.
		if errors.Is(err, sql.ErrNoRows) {

			// Error cad oo sheegaya in
			// Lab Request-ka uusan jirin.
			return nil, errors.New(
				"lab request not found",
			)
		}

		// Error kale oo database ah.
		return nil, err
	}

	// Lab Request-ka la helay ayaa la celinayaa.
	return &request, nil
}

// =====================================================
// ADD LAB RESULT
// =====================================================
//
// Method-kan wuxuu ku darayaa Result Lab Request.
//
// Flow:
//
// 1. Check Lab Request
//        ↓
// 2. Check Duplicate Result
//        ↓
// 3. INSERT Result
//        ↓
// 4. Update Lab Request Status
//        ↓
// 5. Return Result
//
// =====================================================

func (r *labRepository) AddLabResult(
	req *models.AddLabResultRequest,
) (*models.LabResult, error) {

	// -----------------------------------------------
	// CHECK LAB REQUEST
	// -----------------------------------------------
	//
	// Marka hore waa inaan hubinnaa in Lab Request-ka
	// uu database-ka ku jiro.
	//
	// Haddii request-ku uusan jirin,
	// Result lama gelin karo.

	var requestExists int

	// Query wuxuu raadinayaa Lab Request ID.
	err := r.db.QueryRow(`
		SELECT id
		FROM lab_requests
		WHERE id = $1
	`,
		req.LabRequestID,
	).Scan(&requestExists)

	// Haddii error dhaco.
	if err != nil {

		// Lab Request lama helin.
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New(
				"lab request not found",
			)
		}

		// Error kale oo database ah.
		return nil, err
	}

	// Haddii aan halkan nimid,
	// Lab Request-ka wuu jiraa.

	// -----------------------------------------------
	// CHECK DUPLICATE RESULT
	// -----------------------------------------------
	//
	// Waxaan hubineynaa in Lab Request-kan
	// hore Result loogu daray iyo in kale.
	//
	// Hal Lab Request → Hal Lab Result
	//
	// Haddii Result hore u jiro,
	// Result kale lama gelinayo.

	var existingID int

	err = r.db.QueryRow(`
		SELECT id
		FROM lab_results
		WHERE lab_request_id = $1
		LIMIT 1
	`,
		req.LabRequestID,
	).Scan(&existingID)

	// Haddii query-gu si guul leh u helo row,
	// Result hore ayuu u jiraa.
	if err == nil {
		return nil, errors.New(
			"lab result already exists",
		)
	}

	// Haddii error-ku uusan ahayn ErrNoRows,
	// waxaa jira database error kale.
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// Haddii ErrNoRows yahay,
	// Result hore ma jiro.
	//
	// Sidaas darteed INSERT waa la sameyn karaa.

	// -----------------------------------------------
	// INSERT RESULT
	// -----------------------------------------------
	//
	// Result-ka cusub waxaa lagu gelinayaa
	// lab_results table.

	var result models.LabResult

	err = r.db.QueryRow(`
		INSERT INTO lab_results (
			lab_request_id,
			result,
			created_at
		)
		VALUES (
			$1,
			$2,
			NOW()
		)
		RETURNING
			id,
			lab_request_id,
			result
	`,
		// $1 = Lab Request ID
		req.LabRequestID,

		// $2 = Result
		req.Result,
	).Scan(
		// Database → LabResult model
		&result.ID,
		&result.LabRequestID,
		&result.Result,
	)

	// Haddii INSERT ama Scan error dhaco.
	if err != nil {
		return nil, err
	}

	// -----------------------------------------------
	// UPDATE LAB REQUEST STATUS
	// -----------------------------------------------
	//
	// Marka Result la geliyo,
	// Lab Request status-kiisa waxaa loo beddelayaa:
	//
	// pending
	//    ↓
	// completed
	//
	// Taas waxay ka dhigan tahay in test-kii
	// la dhammeeyay oo result la helay.

	_, err = r.db.Exec(`
		UPDATE lab_requests
		SET status = 'completed'
		WHERE id = $1
	`,
		req.LabRequestID,
	)

	// Haddii UPDATE-ku fashilmo.
	if err != nil {
		return nil, err
	}

	// Result object-ka status-kiisa sidoo kale
	// waxaa loo dejinayaa completed.
	result.Status = "completed"

	// Result-ka ayaa Service-ka loo celinayaa.
	return &result, nil
}

// =====================================================
// GET LAB RESULTS
// =====================================================
//
// Method-kan wuxuu soo qaadayaa Lab Results.
//
// Halkan waxaa la isticmaalayaa:
//
// LEFT JOIN
//
// Sababta:
//
// Lab Request kasta Result ma yeelan karo.
//
// Tusaale:
//
// Lab Request 1 → Result jiro
// Lab Request 2 → Result ma jiro
//
// LEFT JOIN wuxuu noo ogolaanayaa inaan Lab Request
// labadaba soo helno.
//
// Haddii Result uusan jirin:
//
// Result = "No Result"
//
// =====================================================

func (r *labRepository) GetLabResults() (
	[]models.LabResult,
	error,
) {

	// -------------------------------------------------
	// SQL QUERY
	// -------------------------------------------------
	//
	// lr = lab_requests
	// res = lab_results
	//
	// LEFT JOIN:
	//
	// lab_requests
	//       ↓
	// lab_results
	//
	// JOIN condition:
	//
	// lr.id = res.lab_request_id
	//
	// COALESCE(res.id, 0):
	// Haddii result uusan jirin → ID = 0
	//
	// COALESCE(res.result, 'No Result'):
	// Haddii result uusan jirin → "No Result"
	//
	// COALESCE(lr.status, 'pending'):
	// Haddii status-ku NULL yahay → pending

	rows, err := r.db.Query(`
		SELECT
			lr.id,
			lr.booking_id,
			lr.patient_name,
			lr.patient_phone,
			lr.test_name,
			lr.doctor_name,
			COALESCE(res.id, 0),
			COALESCE(res.result, 'No Result'),
			COALESCE(lr.status, 'pending')
		FROM lab_requests lr
		LEFT JOIN lab_results res
			ON lr.id = res.lab_request_id
		ORDER BY lr.id DESC
	`)

	// Haddii query-gu fashilmo.
	if err != nil {
		return nil, err
	}

	// Rows-ka waa la xirayaa marka method-ku dhamaado.
	defer rows.Close()

	// Slice loogu talagalay Lab Results.
	results := make(
		[]models.LabResult,
		0,
	)

	// Row kasta ayaa la akhrinayaa.
	for rows.Next() {

		// Object cusub oo LabResult ah.
		var result models.LabResult

		// Database row → LabResult model.
		err := rows.Scan(
			&result.LabRequestID,
			&result.BookingID,
			&result.PatientName,
			&result.PatientPhone,
			&result.TestName,
			&result.DoctorName,
			&result.ID,
			&result.Result,
			&result.Status,
		)

		// Haddii Scan-ku fashilmo.
		if err != nil {
			return nil, err
		}

		// Result-ka lagu darayo slice-ka.
		results = append(
			results,
			result,
		)
	}

	// Hubinta error kasta oo dhacay inta rows-ka
	// la dhex socday.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Dhammaan Lab Results-ka ayaa la celinayaa.
	return results, nil
}

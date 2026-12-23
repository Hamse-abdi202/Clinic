package repository

import (
	"clinic-system/models"
	"database/sql"
	"errors"
	"strconv"
)

// =====================================================
// MEDICATION REPOSITORY
// =====================================================
//
// Repository-kan wuxuu mas'uul ka yahay la shaqeynta
// database-ka ee Medication.
//
// Shaqooyinka uu qabanayo:
//
// 1. Add Medication
// 2. Get All Medications
// 3. Search Medication
// 4. Get Medication By ID
// 5. Update Medication
// 6. Delete Medication
//
// Repository-ku wuxuu isticmaalaa:
//
// database/sql
//      ↓
// PostgreSQL
//
// Repository-ku MA qabanayo:
//
// ❌ Gin
// ❌ HTTP
// ❌ JSON
// ❌ HTTP Status Code
// ❌ Business Logic
//
// Flow:
//
// Client
//    ↓
// Router
//    ↓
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
// =====================================================

// =====================================================
// MEDICATION REPOSITORY INTERFACE
// =====================================================
//
// Interface-kan wuxuu qeexayaa methods-ka uu
// Medication Repository leeyahay.
//
// Service-ku wuxuu la shaqeyn karaa interface-kan
// isagoo aan u baahnayn inuu ogaado implementation-ka
// gudaha repository-ga.
//
// =====================================================

type MedicationRepository interface {

	// AddMedication:
	// Medication cusub ayuu database-ka gelinayaa.
	//
	// req:
	// Waa xogta medication-ka cusub.
	//
	// Returns:
	// Medication-ka la abuuray + error haddii uu jiro.
	AddMedication(
		req *models.CreateMedicationRequest,
	) (*models.Medication, error)

	// GetMedications:
	// Dhammaan medications-ka ayuu database-ka
	// kasoo qaadanayaa.
	GetMedications() (
		[]models.Medication,
		error,
	)

	// SearchMedications:
	// Medication ayuu ku raadinayaa search keyword.
	SearchMedications(
		query string,
	) ([]models.Medication, error)

	// GetMedicationByID:
	// Hal medication ayuu ku raadinayaa ID.
	GetMedicationByID(
		id int,
	) (*models.Medication, error)

	// UpdateMedication:
	// Medication jira ayuu database-ka ku cusbooneysiinayaa.
	UpdateMedication(
		id int,
		req *models.UpdateMedicationRequest,
	) (*models.Medication, error)

	// DeleteMedication:
	// Medication ayuu database-ka ka tirtirayaa.
	DeleteMedication(
		id int,
	) error
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// medicationRepository waa implementation-ka dhabta ah
// ee MedicationRepository interface.
//
// db *sql.DB:
//
// Waa database connection-ka.
//
// Repository-kan wuxuu db-kan u isticmaalaa:
//
// - Query()
// - QueryRow()
// - Exec()
//
// =====================================================

type medicationRepository struct {

	// db waa connection-ka PostgreSQL.
	db *sql.DB
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewMedicationRepository wuxuu abuuraa
// medicationRepository cusub.
//
// Waxaa loo soo diraa:
//
// db *sql.DB
//
// Kadib db-ga waxaa lagu kaydinayaa repository-ga.
//
// Flow:
//
// Database Connection
//       ↓
// NewMedicationRepository(db)
//       ↓
// medicationRepository
//       ↓
// MedicationService
//
// =====================================================

func NewMedicationRepository(
	db *sql.DB,
) MedicationRepository {

	return &medicationRepository{
		db: db,
	}
}

// =====================================================
// ADD MEDICATION
// =====================================================
//
// Method-kan wuxuu medication cusub ku gelinayaa
// database-ka.
//
// SQL operation:
//
// INSERT
//
// Table:
//
// medications
//
// Fields:
//
// - name
// - category
// - dosage
// - stock_quantity
// - price
//
// RETURNING:
// PostgreSQL wuxuu soo celinayaa medication-ka
// cusub kadib INSERT.
//
// =====================================================

func (r *medicationRepository) AddMedication(
	req *models.CreateMedicationRequest,
) (*models.Medication, error) {

	// Object-kan ayaa lagu kaydinayaa
	// xogta medication-ka database-ku soo celiyo.
	var medication models.Medication

	// QueryRow waxaa loo isticmaalaa marka aan
	// file/row gaar ah filayno.
	//
	// INSERT:
	// Medication cusub ayaa database-ka lagu gelinayaa.
	//
	// $1 = Name
	// $2 = Category
	// $3 = Dosage
	// $4 = Stock
	// $5 = Price
	//
	// RETURNING:
	// Database-ku wuxuu soo celinayaa xogta
	// medication-ka cusub.
	err := r.db.QueryRow(`
		INSERT INTO medications (
			name,
			category,
			dosage,
			stock_quantity,
			price
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5
		)
		RETURNING
			id,
			name,
			category,
			dosage,
			stock_quantity,
			price
	`,
		// $1
		req.Name,

		// $2
		req.Category,

		// $3
		req.Dosage,

		// $4
		req.Stock,

		// $5
		req.Price,
	).Scan(
		// Database values → Medication model
		&medication.ID,
		&medication.Name,
		&medication.Category,
		&medication.Dosage,
		&medication.Stock,
		&medication.Price,
	)

	// Haddii INSERT ama Scan error dhaco.
	if err != nil {
		return nil, err
	}

	// Medication-ka cusub ayaa Service-ka loo celinayaa.
	return &medication, nil
}

// =====================================================
// GET ALL MEDICATIONS
// =====================================================
//
// Method-kan wuxuu kasoo qaadanayaa
// dhammaan medications-ka database-ka.
//
// SQL:
//
// SELECT
//     id,
//     name,
//     category,
//     dosage,
//     stock_quantity,
//     price
//
// ORDER BY id DESC
//
// DESC:
// Medication-ka ugu dambeeyay ayaa marka hore
// soo muuqanaya.
//
// =====================================================

func (r *medicationRepository) GetMedications() (
	[]models.Medication,
	error,
) {

	// SQL query-ga lagu soo qaadanayo
	// dhammaan medications-ka.
	rows, err := r.db.Query(`
		SELECT
			id,
			name,
			category,
			dosage,
			stock_quantity,
			price
		FROM medications
		ORDER BY id DESC
	`)

	// Haddii query-gu fashilmo.
	if err != nil {
		return nil, err
	}

	// Marka function-ku dhamaado,
	// rows waa in la xiraa.
	defer rows.Close()

	// Slice madhan oo lagu kaydinayo
	// medications-ka.
	medications := make(
		[]models.Medication,
		0,
	)

	// rows.Next():
	// Row kasta ayuu mid mid u akhrinayaa.
	for rows.Next() {

		// Medication object cusub.
		var medication models.Medication

		// Database row → Medication model.
		err := rows.Scan(
			&medication.ID,
			&medication.Name,
			&medication.Category,
			&medication.Dosage,
			&medication.Stock,
			&medication.Price,
		)

		// Haddii Scan error dhaco.
		if err != nil {
			return nil, err
		}

		// Medication-ka lagu darayo slice-ka.
		medications = append(
			medications,
			medication,
		)
	}

	// Hubinta haddii error dhacay inta rows-ka
	// la dhex socday.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Dhammaan medications-ka ayaa la celinayaa.
	return medications, nil
}

// =====================================================
// SEARCH MEDICATIONS
// =====================================================
//
// Method-kan wuxuu medication ku raadinayaa
// search keyword.
//
// Waxaa lagu raadinayaa:
//
// 1. Medication name
// 2. Medication ID
//
// ILIKE:
// PostgreSQL ILIKE wuxuu sameeyaa
// case-insensitive search.
//
// Tusaale:
//
// query = "para"
//
// Waxaa laga yaabaa inuu helo:
//
// Paracetamol
// PARACETAMOL
// paracetamol
//
// =====================================================

func (r *medicationRepository) SearchMedications(
	query string,
) ([]models.Medication, error) {

	// Query database-ka loogu dirayo search.
	rows, err := r.db.Query(`
		SELECT
			id,
			name,
			category,
			dosage,
			stock_quantity,
			price
		FROM medications
		WHERE
			name ILIKE '%' || $1 || '%'
			OR CAST(id AS TEXT) = $1
		ORDER BY id DESC
	`,
		// $1 = search keyword
		query,
	)

	// Haddii database query-ga fashilmo.
	if err != nil {
		return nil, err
	}

	// Rows-ka waa la xirayaa marka function-ku dhamaado.
	defer rows.Close()

	// Slice loogu talagalay search results.
	medications := make(
		[]models.Medication,
		0,
	)

	// Row kasta ayaa la akhrinayaa.
	for rows.Next() {

		// Medication object cusub.
		var medication models.Medication

		// Database row → Medication model.
		err := rows.Scan(
			&medication.ID,
			&medication.Name,
			&medication.Category,
			&medication.Dosage,
			&medication.Stock,
			&medication.Price,
		)

		// Haddii Scan error dhaco.
		if err != nil {
			return nil, err
		}

		// Search result-ka lagu darayo slice-ka.
		medications = append(
			medications,
			medication,
		)
	}

	// Hubinta rows error.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Search results ayaa la celinayaa.
	return medications, nil
}

// =====================================================
// GET MEDICATION BY ID
// =====================================================
//
// Method-kan wuxuu medication gaar ah ku raadinayaa ID.
//
// Tusaale:
//
// GET /medications/5
//
// id = 5
//
// SQL:
//
// WHERE id = $1
//
// =====================================================

func (r *medicationRepository) GetMedicationByID(
	id int,
) (*models.Medication, error) {

	// Object lagu kaydinayo medication-ka.
	var medication models.Medication

	// QueryRow waxaa loo isticmaalayaa hal medication.
	err := r.db.QueryRow(`
		SELECT
			id,
			name,
			category,
			dosage,
			stock_quantity,
			price
		FROM medications
		WHERE id = $1
	`,
		// $1 = medication ID
		id,
	).Scan(
		// Database → Medication model
		&medication.ID,
		&medication.Name,
		&medication.Category,
		&medication.Dosage,
		&medication.Stock,
		&medication.Price,
	)

	// Haddii error dhaco.
	if err != nil {

		// sql.ErrNoRows:
		// Medication-ka lama helin.
		if errors.Is(err, sql.ErrNoRows) {

			return nil, errors.New(
				"medication not found",
			)
		}

		// Haddii uu yahay database error kale.
		return nil, err
	}

	// Medication-ka la helay ayaa la celinayaa.
	return &medication, nil
}

// =====================================================
// UPDATE MEDICATION
// =====================================================
//
// Method-kan wuxuu cusbooneysiinayaa medication jira.
//
// SQL operation:
//
// UPDATE
//
// Fields-ka la update-gareynayo:
//
// - name
// - category
// - dosage
// - stock_quantity
// - price
//
// WHERE id = $6
//
// RETURNING:
// Medication-ka updated ayaa dib loo soo celinayaa.
//
// =====================================================

func (r *medicationRepository) UpdateMedication(
	id int,
	req *models.UpdateMedicationRequest,
) (*models.Medication, error) {

	// Object lagu kaydinayo medication-ka
	// kadib update.
	var medication models.Medication

	// UPDATE query.
	err := r.db.QueryRow(`
		UPDATE medications
		SET
			name = $1,
			category = $2,
			dosage = $3,
			stock_quantity = $4,
			price = $5
		WHERE id = $6
		RETURNING
			id,
			name,
			category,
			dosage,
			stock_quantity,
			price
	`,
		// $1
		req.Name,

		// $2
		req.Category,

		// $3
		req.Dosage,

		// $4
		req.Stock,

		// $5
		req.Price,

		// $6
		id,
	).Scan(
		// Database result → Medication model
		&medication.ID,
		&medication.Name,
		&medication.Category,
		&medication.Dosage,
		&medication.Stock,
		&medication.Price,
	)

	// Haddii UPDATE ama Scan error dhaco.
	if err != nil {

		// Haddii medication-ka ID-gaas uusan jirin.
		if errors.Is(err, sql.ErrNoRows) {

			return nil, errors.New(
				"medication not found",
			)
		}

		// Database error kale.
		return nil, err
	}

	// Medication-ka updated ayaa la celinayaa.
	return &medication, nil
}

// =====================================================
// DELETE MEDICATION
// =====================================================
//
// Method-kan wuxuu medication ka tirtirayaa
// database-ka.
//
// SQL:
//
// DELETE FROM medications
// WHERE id = $1
//
// Kadib waxaa la isticmaalaa:
//
// RowsAffected()
//
// Si loo ogaado haddii medication dhab ahaan
// la tirtiray.
//
// =====================================================

func (r *medicationRepository) DeleteMedication(
	id int,
) error {

	// Exec waxaa loo isticmaalaa SQL operation
	// aan u baahnayn in row la Scan-gareeyo.
	//
	// DELETE waa operation noocaas ah.
	result, err := r.db.Exec(`
		DELETE FROM medications
		WHERE id = $1
	`,
		// $1 = medication ID
		id,
	)

	// Haddii DELETE query-ga fashilmo.
	if err != nil {
		return err
	}

	// RowsAffected wuxuu sheegaa inta rows
	// database-ka laga saaray.
	rowsAffected, err := result.RowsAffected()

	// Haddii RowsAffected error dhaco.
	if err != nil {
		return err
	}

	// Haddii 0 rows la tirtiray:
	//
	// Medication ID-ga lama helin.
	if rowsAffected == 0 {

		return errors.New(
			"medication not found",
		)
	}

	// Haddii halkan la gaaro,
	// medication-ka si guul leh ayaa loo tirtiray.
	return nil
}

// =====================================================
// HELPER
// =====================================================
//
// Helper-kan wuxuu string ID u beddelayaa integer.
//
// Tusaale:
//
// id = "15"
//
// strconv.Atoi("15")
//        ↓
// 15
//
// Tani waxay faa'iido leedahay haddii ID uu ka yimaado:
//
// c.Param("id")
//
// Sababtoo ah:
//
// c.Param("id")
//        ↓
// string
//
// Laakiin Repository/Service wuxuu u baahan karaa:
//
// int
//
// Sidaas darteed:
//
// string → int
//
// =====================================================

func parseMedicationID(id string) (int, error) {

	// strconv.Atoi wuxuu string-ka u beddelayaa int.
	//
	// "123" → 123
	//
	// Haddii string-ku uusan number ahayn:
	//
	// "abc" → error
	return strconv.Atoi(id)
}

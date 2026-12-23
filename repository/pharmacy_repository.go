package repository

import (
	"database/sql"
	"errors"

	"clinic-system/models"
)

// =====================================================
// PHARMACY REPOSITORY INTERFACE
// =====================================================
//
// PharmacyRepository waa interface qeexaya
// shaqooyinka database-ka ee Pharmacy.
//
// Repository layer-ku wuxuu mas'uul ka yahay:
//
// 1. Database queries
// 2. SELECT
// 3. INSERT
// 4. UPDATE
// 5. Database transaction
//
// Repository-ku MA qabto:
//
// ❌ Gin
// ❌ HTTP
// ❌ JSON
// ❌ HTTP Status Code
// ❌ Business logic-ka weyn
//
// Business logic-ka sida:
//
// - prescription ma la dispense-gareyn karaa?
// - stock ma ku filan yahay?
// - medicine hore ma loo dispense-gareeyay?
//
// inta badan Service ayaa go'aamiya.
//
// Laakiin transaction-ka muhiimka ah ee database-ka
// waxaa Repository-ku si ammaan ah u fulinayaa.
//
// Flow:
//
// PharmacyHandler
//       ↓
// PharmacyService
//       ↓
// PharmacyRepository
//       ↓
// database/sql
//       ↓
// PostgreSQL
//
// =====================================================

type PharmacyRepository interface {

	// -------------------------------------------------
	// GET PRESCRIPTION INFORMATION
	// -------------------------------------------------
	//
	// Waxaa laga helayaa prescription-ka:
	//
	// - medication_id
	// - quantity
	// - status
	//
	// PharmacyService ayaa xogtan isticmaali doona
	// si uu u ogaado medicine-ka iyo quantity-ga
	// la dispense-gareynayo.
	GetPrescriptionForDispense(
		prescriptionID int,
	) (*models.PrescriptionForDispense, error)

	// -------------------------------------------------
	// GET MEDICATION INFORMATION
	// -------------------------------------------------
	//
	// Waxaa laga helayaa medication-ka:
	//
	// - id
	// - name
	// - stock
	// - price
	//
	// Xogtan waxaa loo isticmaalaa marka
	// medicine la dispense-gareynayo.
	GetMedicationForDispense(
		medicationID int,
	) (*models.MedicationForDispense, error)

	// -------------------------------------------------
	// COMPLETE DISPENSE TRANSACTION
	// -------------------------------------------------
	//
	// Method-kan wuxuu qabtaa transaction-ka weyn:
	//
	// 1. Prescription lock
	// 2. Stock check
	// 3. Stock reduction
	// 4. Pharmacy history insert
	// 5. Prescription status update
	// 6. Commit
	//
	// Haddii wax qaldamaan:
	//
	// → Rollback
	//
	DispenseMedication(
		data models.DispenseData,
	) error

	// -------------------------------------------------
	// GET ALL PHARMACY DISPENSE HISTORY
	// -------------------------------------------------
	//
	// Waxaa laga helayaa dhammaan medicines-kii
	// hore loo dispense-gareeyay.
	GetDispenses() ([]models.PharmacyDispense, error)

	// -------------------------------------------------
	// GET ONE DISPENSE
	// -------------------------------------------------
	//
	// Waxaa lagu raadinayaa dispense gaar ah
	// iyadoo la adeegsanayo ID.
	GetDispenseByID(
		id int,
	) (*models.PharmacyDispense, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// pharmacyRepository waa implementation-ka
// dhabta ah ee PharmacyRepository.
//
// db *sql.DB:
// Waa connection-ka database-ka PostgreSQL.
//
// =====================================================

type pharmacyRepository struct {

	// db waxaa lagu isticmaalaa SQL queries.
	db *sql.DB
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewPharmacyRepository wuxuu abuuraa
// pharmacyRepository.
//
// Waxaa loo soo diraa database connection.
//
// Flow:
//
// db
// ↓
// NewPharmacyRepository(db)
// ↓
// pharmacyRepository
// ↓
// PharmacyService
//
// =====================================================

func NewPharmacyRepository(
	db *sql.DB,
) PharmacyRepository {

	return &pharmacyRepository{
		db: db,
	}
}

// =====================================================
// GET PRESCRIPTION
// =====================================================
//
// Method-kan wuxuu database-ka kasoo helayaa
// prescription-ka la rabo in la dispense-gareeyo.
//
// Waxaa laga helayaa:
//
// - medication_id
// - quantity
// - status
//
// Table:
//
// prescriptions
//
// WHERE id = $1
//
// $1 = prescriptionID
//
// =====================================================

func (r *pharmacyRepository) GetPrescriptionForDispense(
	prescriptionID int,
) (*models.PrescriptionForDispense, error) {

	// Object lagu kaydinayo xogta
	// prescription-ka.
	var prescription models.PrescriptionForDispense

	// QueryRow waxaa loo isticmaalaa marka
	// hal record la filayo.
	err := r.db.QueryRow(`
		SELECT
			medication_id,
			quantity,
			COALESCE(status, 'pending')
		FROM prescriptions
		WHERE id = $1
	`,
		// $1 = Prescription ID
		prescriptionID,
	).Scan(
		// Database values → Go struct
		&prescription.MedicationID,
		&prescription.Quantity,
		&prescription.Status,
	)

	// Haddii query-ga error keeno.
	if err != nil {

		// Haddii prescription-ka uusan jirin.
		if errors.Is(err, sql.ErrNoRows) {

			return nil, errors.New(
				"prescription not found",
			)
		}

		// Database error kale.
		return nil, err
	}

	// Prescription-ka la helay ayaa la celinayaa.
	return &prescription, nil
}

// =====================================================
// GET MEDICATION
// =====================================================
//
// Method-kan wuxuu database-ka kasoo helayaa
// medicine-ka prescription-ku tilmaamayo.
//
// Waxaa laga helayaa:
//
// - medication id
// - name
// - stock
// - price
//
// Table:
//
// medications
//
// =====================================================

func (r *pharmacyRepository) GetMedicationForDispense(
	medicationID int,
) (*models.MedicationForDispense, error) {

	// Object lagu kaydinayo medication-ka.
	var medication models.MedicationForDispense

	// Database query.
	err := r.db.QueryRow(`
		SELECT
			id,
			name,
			stock,
			price
		FROM medications
		WHERE id = $1
	`,
		// $1 = Medication ID
		medicationID,
	).Scan(
		// Database → Go struct
		&medication.ID,
		&medication.Name,
		&medication.Stock,
		&medication.Price,
	)

	// Haddii query-ga error keeno.
	if err != nil {

		// Haddii medication-ka uusan jirin.
		if errors.Is(err, sql.ErrNoRows) {

			return nil, errors.New(
				"medication not found",
			)
		}

		// Database error kale.
		return nil, err
	}

	// Medication-ka la helay ayaa la celinayaa.
	return &medication, nil
}

// =====================================================
// DISPENSE MEDICATION
// =====================================================
//
// Method-kan waa qaybta ugu muhiimsan
// ee Pharmacy Repository.
//
// Waxaa la isticmaalayaa DATABASE TRANSACTION.
//
// Transaction-ku wuxuu xaqiijinayaa in dhammaan
// operations-ku ay wada guuleystaan.
//
// Ama:
//
// dhammaantood way dhacayaan.
//
// Ama:
//
// dhammaantood waa rollback.
//
// =====================================================
//
// Transaction Flow:
//
// 1. Validate data
// 2. Start transaction
// 3. Lock prescription
// 4. Check medication
// 5. Check quantity
// 6. Check status
// 7. Check stock
// 8. Reduce stock
// 9. Save pharmacy history
// 10. Update prescription status
// 11. Commit
//
// Haddii wax qaldamaan:
//
// → Rollback
//
// =====================================================

func (r *pharmacyRepository) DispenseMedication(
	data models.DispenseData,
) error {

	// =================================================
	// VALIDATE DATA
	// =================================================
	//
	// Kahor inta aan database transaction la bilaabin,
	// waxaan hubineynaa in IDs iyo quantity sax yihiin.
	//
	// =================================================

	// Prescription ID waa inuu ka weyn yahay 0.
	if data.PrescriptionID <= 0 {

		return errors.New(
			"prescription id is required",
		)
	}

	// Medication ID waa inuu ka weyn yahay 0.
	if data.MedicationID <= 0 {

		return errors.New(
			"medication id is required",
		)
	}

	// Quantity waa inay ka weyn tahay 0.
	if data.Quantity <= 0 {

		return errors.New(
			"invalid quantity",
		)
	}

	// =================================================
	// START TRANSACTION
	// =================================================
	//
	// Begin() wuxuu bilaabayaa database transaction.
	//
	// Hadda operations-ka soo socda waxay ku socdaan
	// transaction-kan.
	//
	// =================================================

	tx, err := r.db.Begin()

	if err != nil {

		return errors.New(
			"failed to start transaction",
		)
	}

	// =================================================
	// ROLLBACK IF ERROR
	// =================================================
	//
	// Haddii function-ku return sameeyo ka hor Commit(),
	// Rollback ayaa isku dayaya inuu cancel-gareeyo
	// transaction-ka.
	//
	// Haddii Commit() uu hore u dhacay,
	// Rollback wax saameyn ah ma yeelanayo.
	//
	// =================================================

	defer func() {
		_ = tx.Rollback()
	}()

	// =================================================
	// 1. LOCK PRESCRIPTION
	// =================================================
	//
	// FOR UPDATE wuxuu row-ga prescription-ka
	// u sameynayaa lock.
	//
	// Tani waxay ka hortagtaa xaalad sida:
	//
	// Pharmacy A → dispense
	// Pharmacy B → isla waqtigaas dispense
	//
	// Labaduba ma isticmaali karaan row-ga
	// si isku mar ah.
	//
	// =================================================

	var (
		prescriptionMedicationID int
		prescriptionQuantity     int
		prescriptionStatus       string
	)

	err = tx.QueryRow(`
		SELECT
			medication_id,
			quantity,
			COALESCE(status, 'pending')
		FROM prescriptions
		WHERE id = $1
		FOR UPDATE
	`,
		data.PrescriptionID,
	).Scan(
		&prescriptionMedicationID,
		&prescriptionQuantity,
		&prescriptionStatus,
	)

	// Haddii prescription-ka la waayo
	// ama database error dhaco.
	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {

			return errors.New(
				"prescription not found",
			)
		}

		return err
	}

	// =================================================
	// 2. CHECK PRESCRIPTION MEDICATION
	// =================================================
	//
	// Waxaan hubineynaa in medication-ka
	// prescription-ku leeyahay uu yahay
	// medication-ka la dispense-gareynayo.
	//
	// Tusaale:
	//
	// Prescription → Medication 5
	// Request      → Medication 7
	//
	// Waa khalad.
	//
	// =================================================

	if prescriptionMedicationID != data.MedicationID {

		return errors.New(
			"prescription medication mismatch",
		)
	}

	// =================================================
	// 3. CHECK PRESCRIPTION QUANTITY
	// =================================================
	//
	// Quantity-ga request-ka waa inuu la mid yahay
	// quantity-ga prescription-ka.
	//
	// Tusaale:
	//
	// Prescription quantity = 10
	// Request quantity       = 5
	//
	// Waa mismatch.
	//
	// =================================================

	if prescriptionQuantity != data.Quantity {

		return errors.New(
			"prescription quantity mismatch",
		)
	}

	// =================================================
	// 4. CHECK STATUS
	// =================================================
	//
	// Haddii prescription hore loo dispense-gareeyay,
	// lama dispense-gareyn karo mar kale.
	//
	// =================================================

	if prescriptionStatus == "dispensed" {

		return errors.New(
			"medicine already dispensed",
		)
	}

	// =================================================
	// 5. CHECK MEDICATION STOCK
	// =================================================
	//
	// Halkan database-ka waxaa laga helayaa
	// stock-ka hadda jira.
	//
	// FOR UPDATE:
	// Medication row-ga sidoo kale waa la lock-gareynayaa.
	//
	// =================================================

	var stock int

	err = tx.QueryRow(`
		SELECT stock
		FROM medications
		WHERE id = $1
		FOR UPDATE
	`,
		data.MedicationID,
	).Scan(&stock)

	// Haddii medication-ka uusan jirin.
	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {

			return errors.New(
				"medication not found",
			)
		}

		return err
	}

	// =================================================
	// 6. CHECK STOCK
	// =================================================
	//
	// Waxaan hubineynaa in stock-ku ku filan yahay
	// quantity-ga la rabo.
	//
	// Tusaale:
	//
	// Stock    = 3
	// Quantity = 5
	//
	// 3 < 5
	//
	// Sidaas darteed:
	// "not enough stock"
	//
	// =================================================

	if stock < data.Quantity {

		return errors.New(
			"not enough stock",
		)
	}

	// =================================================
	// 7. UPDATE STOCK
	// =================================================
	//
	// Hadda medicine stock-ka waa la dhimayaa.
	//
	// Tusaale:
	//
	// Stock = 20
	// Quantity = 5
	//
	// New Stock = 15
	//
	// updated_at = NOW()
	//
	// =================================================

	result, err := tx.Exec(`
		UPDATE medications
		SET
			stock = stock - $1,
			updated_at = NOW()
		WHERE
			id = $2
			AND stock >= $1
	`,
		// $1 = quantity la bixiyay
		data.Quantity,

		// $2 = medication ID
		data.MedicationID,
	)

	// Haddii update-ku fashilmo.
	if err != nil {

		return errors.New(
			"failed to update medicine stock",
		)
	}

	// =================================================
	// CHECK UPDATE
	// =================================================
	//
	// RowsAffected() wuxuu sheegaya inta row
	// database-ka la update-gareeyay.
	//
	// Haddii 0:
	// medication lama update-gareyn.
	//
	// =================================================

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rowsAffected == 0 {

		return errors.New(
			"not enough stock",
		)
	}

	// =================================================
	// 8. SAVE PHARMACY HISTORY
	// =================================================
	//
	// Hadda stock waa la dhimay.
	//
	// Waxaan sidoo kale kaydinaynaa history-ga
	// pharmacy dispense.
	//
	// Table:
	//
	// pharmacy_dispenses
	//
	// Waxaa la kaydinayaa:
	//
	// - prescription_id
	// - medication_id
	// - quantity
	// - dispensed_by
	// - created_at
	//
	// =================================================

	_, err = tx.Exec(`
		INSERT INTO pharmacy_dispenses (
			prescription_id,
			medication_id,
			quantity,
			dispensed_by,
			created_at
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			NOW()
		)
	`,
		data.PrescriptionID,
		data.MedicationID,
		data.Quantity,
		data.DispensedBy,
	)

	// Haddii history-ga la kaydin waayo,
	// transaction-ka wuxuu ku dhammaanayaa error
	// waxaana defer rollback sameynayaa.
	if err != nil {

		return errors.New(
			"failed to save pharmacy dispense history",
		)
	}

	// =================================================
	// 9. UPDATE PRESCRIPTION STATUS
	// =================================================
	//
	// Prescription-ka hadda waxaa loo beddelayaa:
	//
	// status = dispensed
	//
	// AND status <> 'dispensed'
	//
	// wuxuu xaqiijinayaa inuusan horey u ahayn
	// dispensed.
	//
	// =================================================

	result, err = tx.Exec(`
		UPDATE prescriptions
		SET
			status = 'dispensed'
		WHERE
			id = $1
			AND status <> 'dispensed'
	`,
		data.PrescriptionID,
	)

	// Haddii update-ku fashilmo.
	if err != nil {

		return errors.New(
			"failed to update prescription status",
		)
	}

	// =================================================
	// CHECK PRESCRIPTION UPDATE
	// =================================================
	//
	// Waxaan hubineynaa in prescription-ka
	// dhab ahaan la update-gareeyay.
	//
	// Haddii rowsAffected = 0:
	//
	// - prescription hore ayaa loo dispense-gareeyay
	//   ama
	// - prescription-ka lama helin
	//
	// =================================================

	rowsAffected, err = result.RowsAffected()

	if err != nil {
		return err
	}

	if rowsAffected == 0 {

		return errors.New(
			"prescription already dispensed or not found",
		)
	}

	// =================================================
	// 10. COMMIT
	// =================================================
	//
	// Commit() wuxuu xaqiijinayaa dhammaan
	// database operations-kii transaction-ka.
	//
	// Haddii Commit uu guuleysto:
	//
	// ✔ Stock waa la dhimay
	// ✔ Pharmacy history waa la kaydiyay
	// ✔ Prescription status waa dispensed
	//
	// =================================================

	if err := tx.Commit(); err != nil {

		return errors.New(
			"failed to commit dispense transaction",
		)
	}

	// Haddii wax walba sax yihiin,
	// dispense transaction-ku waa successful.
	return nil
}

// =====================================================
// GET ALL DISPENSES
// =====================================================
//
// Endpoint:
//
// GET /pharmacy/dispenses
//
// Method-kan wuxuu soo qaadayaa dhammaan
// pharmacy dispense history.
//
// Waxaa la isku xirayaa:
//
// pharmacy_dispenses
//        ↓
// medications
//
// JOIN-ka waxaa loo isticmaalaa in
// medication name iyo price loo helo.
//
// =====================================================

func (r *pharmacyRepository) GetDispenses() ([]models.PharmacyDispense, error) {

	// SQL query.
	rows, err := r.db.Query(`
		SELECT
			pd.id,
			pd.prescription_id,
			pd.medication_id,
			m.name,
			pd.quantity,
			m.price,
			(m.price * pd.quantity) AS total_price,
			pd.dispensed_by,
			pd.created_at::text
		FROM pharmacy_dispenses pd
		JOIN medications m
			ON m.id = pd.medication_id
		ORDER BY pd.id DESC
	`)

	// Haddii query-ga fashilmo.
	if err != nil {
		return nil, err
	}

	// Rows-ka waa la xirayaa marka function-ku
	// dhammaado.
	defer rows.Close()

	// Slice lagu kaydinayo dispense history.
	dispenses := make(
		[]models.PharmacyDispense,
		0,
	)

	// Row kasta ayaa la akhrinayaa.
	for rows.Next() {

		// Object cusub oo dispense ah.
		var dispense models.PharmacyDispense

		// Database row → Go struct.
		err := rows.Scan(
			&dispense.ID,
			&dispense.PrescriptionID,
			&dispense.MedicationID,
			&dispense.Medication,
			&dispense.Quantity,
			&dispense.UnitPrice,
			&dispense.TotalPrice,
			&dispense.DispensedBy,
			&dispense.CreatedAt,
		)

		// Haddii Scan error dhaco.
		if err != nil {
			return nil, err
		}

		// Dispense-ka slice-ka ayaa lagu darayaa.
		dispenses = append(
			dispenses,
			dispense,
		)
	}

	// =================================================
	// ROW ERROR
	// =================================================
	//
	// Hubin dheeraad ah oo lagu ogaanayo
	// haddii error dhacay intii rows-ka la
	// dhex socday.
	//
	// =================================================

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Dhammaan dispense history ayaa la celinayaa.
	return dispenses, nil
}

// =====================================================
// GET DISPENSE BY ID
// =====================================================
//
// Endpoint:
//
// GET /pharmacy/dispenses/:id
//
// Method-kan wuxuu soo qaadayaa
// dispense record gaar ah.
//
// Tusaale:
//
// /pharmacy/dispenses/10
//
// id = 10
//
// =====================================================

func (r *pharmacyRepository) GetDispenseByID(
	id int,
) (*models.PharmacyDispense, error) {

	// ID waa inuu ka weyn yahay 0.
	if id <= 0 {

		return nil, errors.New(
			"invalid dispense id",
		)
	}

	// Object lagu kaydinayo dispense-ka.
	var dispense models.PharmacyDispense

	// QueryRow:
	// Hal dispense record ayaa la filayaa.
	err := r.db.QueryRow(`
		SELECT
			pd.id,
			pd.prescription_id,
			pd.medication_id,
			m.name,
			pd.quantity,
			m.price,
			(m.price * pd.quantity) AS total_price,
			pd.dispensed_by,
			pd.created_at::text
		FROM pharmacy_dispenses pd
		JOIN medications m
			ON m.id = pd.medication_id
		WHERE pd.id = $1
	`,
		// $1 = Dispense ID
		id,
	).Scan(
		// Database → Go struct
		&dispense.ID,
		&dispense.PrescriptionID,
		&dispense.MedicationID,
		&dispense.Medication,
		&dispense.Quantity,
		&dispense.UnitPrice,
		&dispense.TotalPrice,
		&dispense.DispensedBy,
		&dispense.CreatedAt,
	)

	// Haddii error dhaco.
	if err != nil {

		// Haddii dispense-ka uusan jirin.
		if errors.Is(err, sql.ErrNoRows) {

			return nil, errors.New(
				"dispense not found",
			)
		}

		// Database error kale.
		return nil, err
	}

	// Dispense record-ka la helay ayaa la celinayaa.
	return &dispense, nil
}

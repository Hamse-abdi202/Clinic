package repository

import (
	"database/sql"
	"errors"

	"clinic-system/models"
)

// PRESCRIPTION REPOSITORY INTERFACE
// PrescriptionRepository waa interface qeexaya
// database operations-ka Prescription.
// Repository layer-ka ayaa mas'uul ka ah:
// - Database queries
// - INSERT
// - SELECT
// - UPDATE
// - Transactions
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
// =====================================================

type PrescriptionRepository interface {

	// GET BOOKING//
	// Booking-ka ayaa laga soo helayaa xogta
	// looga baahan yahay prescription-ka:
	// - Patient Name
	// - Patient Phone
	// - Doctor ID
	// - Booking Status
	//
	GetBookingForPrescription(
		bookingID int,
	) (*models.BookingPrescriptionData, error)

	// -------------------------------------------------
	// CREATE PRESCRIPTIONS
	// Waxay abuureysaa prescription(s).
	// Haddii request-ku leeyahay medicines badan,
	// mid kasta wuxuu noqonayaa prescription record.
	//
	CreatePrescriptions(
		req models.PrescriptionRequest,
		booking *models.BookingPrescriptionData,
	) ([]int, error)

	// -------------------------------------------------
	// GET PENDING PRESCRIPTIONS
	// -------------------------------------------------
	// Waxay soo celineysaa prescriptions-ka
	// status-koodu yahay "pending".

	GetPrescriptions() ([]models.Prescription, error)

	// -------------------------------------------------
	// DISPENSE PRESCRIPTIONS
	// -------------------------------------------------
	// Waxay dispense-gareyneysaa prescriptions badan.
	// Waxay:
	// - hubisaa prescription
	// - hubisaa stock
	// - dhimaysaa stock
	// - beddeshaa status
	// - kaydisaa pharmacy history
	//
	DispensePrescriptions(
		req models.DispensePrescriptionsRequest,
	) ([]models.DispensedMedicine, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// prescriptionRepository waa implementation-ka
// PrescriptionRepository interface.
//
// db *sql.DB waa connection-ka PostgreSQL.
//
// =====================================================

type prescriptionRepository struct {
	db *sql.DB
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewPrescriptionRepository wuxuu abuuraa
// prescriptionRepository cusub.
//
// Database connection-ka ayaa lagu inject-gareynayaa.
//
// =====================================================

func NewPrescriptionRepository(
	db *sql.DB,
) PrescriptionRepository {

	return &prescriptionRepository{
		db: db,
	}
}

// =====================================================
// GET BOOKING
// =====================================================
// Method-kan wuxuu database-ka kasoo helayaa
// booking-ka prescription-ka la xiriira.
// Waxaa laga helayaa:
// - patient_name
// - patient_phone
// - doctor_id
// - status

func (r *prescriptionRepository) GetBookingForPrescription(
	bookingID int,
) (*models.BookingPrescriptionData, error) {

	// Object lagu kaydinayo booking information.
	var booking models.BookingPrescriptionData

	// QueryRow waxaa loo isticmaalaa marka
	// hal record la filayo.
	err := r.db.QueryRow(`
		SELECT
			patient_name,
			patient_phone,
			doctor_id,
			status
		FROM bookings
		WHERE id = $1
	`,
		// $1 = Booking ID
		bookingID,
	).Scan(
		// Database → Go struct
		&booking.PatientName,
		&booking.PatientPhone,
		&booking.DoctorID,
		&booking.Status,
	)

	// Haddii query-ga error keeno.
	if err != nil {

		// Haddii booking-ka uusan jirin.
		if errors.Is(err, sql.ErrNoRows) {

			return nil, errors.New(
				"booking not found",
			)
		}

		// Database error kale.
		return nil, err
	}

	// Booking information ayaa la celinayaa.
	return &booking, nil
}

// =====================================================
// CREATE PRESCRIPTIONS
// =====================================================
// Method-kan wuxuu abuuraa prescription records.
// // Waxaa muhiim ah in transaction la isticmaalo,
// sababtoo ah request-ku wuxuu yeelan karaa
// medicines badan.
//
// Tusaale:
//
// Medicine A → prescription
// Medicine B → prescription
// Medicine C → prescription
//
// Haddii Medicine C uu fashilmo,
// A iyo B sidoo kale waa in rollback lagu sameeyaa.
func (r *prescriptionRepository) CreatePrescriptions(
	req models.PrescriptionRequest,
	booking *models.BookingPrescriptionData,
) ([]int, error) {

	// =================================================
	// START TRANSACTION
	// =================================================
	// Transaction wuxuu hubinayaa in
	// prescriptions-ka oo dhan ay wada guuleystaan.

	tx, err := r.db.Begin()

	if err != nil {

		return nil, errors.New(
			"failed to start prescription transaction",
		)
	}

	// Haddii function-ku error ku return sameeyo
	// ka hor Commit(), transaction-ka waa rollback.
	defer tx.Rollback()

	// Slice lagu kaydinayo IDs-ka
	// prescriptions-ka la abuuray.
	prescriptionIDs := make([]int, 0)

	// =================================================
	// LOOP THROUGH MEDICATIONS
	// =================================================
	//
	// Request-ku wuxuu yeelan karaa medicines badan.
	//
	// Sidaas darteed medicine kasta ayaa
	// si gaar ah loo process-gareynayaa.
	//
	// =================================================

	for _, med := range req.Medications {

		// -------------------------------------------------
		// VALIDATE MEDICATION ID
		// -------------------------------------------------
		//
		// Medication ID waa inuu ka weyn yahay 0.

		if med.MedicationID <= 0 {

			return nil, errors.New(
				"invalid medication id",
			)
		}

		// -------------------------------------------------
		// VALIDATE QUANTITY
		// Quantity waa inay ka weyn tahay 0.
		//
		if med.Quantity <= 0 {

			return nil, errors.New(
				"invalid medication quantity",
			)
		}

		// -------------------------------------------------
		// CHECK MEDICATION EXISTS

		// Waxaan hubineynaa in medication-ka
		// database-ka ku jiro.
		//
		// EXISTS wuxuu soo celiyaa:
		//
		// true  → medication wuu jiraa
		// false → medication ma jiro
		//
		// -------------------------------------------------

		var medicationExists bool

		err := tx.QueryRow(`
			SELECT EXISTS(
				SELECT 1
				FROM medications
				WHERE id = $1
			)
		`,
			// $1 = Medication ID
			med.MedicationID,
		).Scan(&medicationExists)

		// Haddii check-ga database-ku fashilmo.
		if err != nil {

			return nil, errors.New(
				"failed to check medication",
			)
		}

		// Haddii medication-ka uusan jirin.
		if !medicationExists {

			return nil, errors.New(
				"medication not found",
			)
		}

		// -------------------------------------------------
		// INSERT PRESCRIPTION
		// -------------------------------------------------
		//
		// Hadda prescription-ka ayaa database-ka
		// lagu kaydinayaa.
		//
		// Status-ka cusub waa:
		//
		// pending
		//
		// created_at:
		// waqtiga record-ka la abuuray.
		//
		// RETURNING id:
		// wuxuu soo celinayaa ID-ga cusub.
		//
		// -------------------------------------------------

		var prescriptionID int

		err = tx.QueryRow(`
			INSERT INTO prescriptions (
				booking_id,
				doctor_id,
				patient_name,
				patient_phone,
				medication_id,
				diagnosis,
				dosage,
				instructions,
				quantity,
				status,
				created_at
			)
			VALUES (
				$1,
				$2,
				$3,
				$4,
				$5,
				$6,
				$7,
				$8,
				$9,
				'pending',
				NOW()
			)
			RETURNING id
		`,
			// Booking-ka uu prescription-ku leeyahay.
			req.BookingID,

			// Doctor-ka qoray prescription-ka.
			req.DoctorID,

			// Patient information-ka booking-ka laga keenay.
			booking.PatientName,
			booking.PatientPhone,

			// Medicine information.
			med.MedicationID,

			// Diagnosis-ka doctor-ku qoray.
			req.Diagnosis,

			// Dosage-ka medicine-ka.
			med.Dosage,

			// Instructions-ka medicine-ka.
			med.Instructions,

			// Tirada medicine-ka.
			med.Quantity,
		).Scan(&prescriptionID)

		// Haddii INSERT-ku fashilmo.
		if err != nil {

			return nil, errors.New(
				"failed to create prescription",
			)
		}

		// ID-ga cusub waxaa lagu darayaa slice-ka.
		prescriptionIDs = append(
			prescriptionIDs,
			prescriptionID,
		)
	}

	// -------------------------------------------------
	// COMMIT
	// -------------------------------------------------
	//
	// Haddii dhammaan medicines-ka si sax ah
	// loo abuuray, transaction-ka waa la commit-gareynayaa.
	//
	// -------------------------------------------------

	if err := tx.Commit(); err != nil {

		return nil, errors.New(
			"failed to commit prescription transaction",
		)
	}

	// Waxaa la celinayaa IDs-ka
	// prescriptions-ka la abuuray.
	return prescriptionIDs, nil
}

// =====================================================
// GET PENDING PRESCRIPTIONS
// =====================================================
//
// Method-kan wuxuu soo qaadayaa
// prescriptions-ka aan weli la dispense-gareyn.
//
// status = 'pending'
//
// Waxaa loo isticmaali karaa pharmacy dashboard.
//
// =====================================================

func (r *prescriptionRepository) GetPrescriptions() (
	[]models.Prescription,
	error,
) {

	// Query wuxuu soo qaadayaa records badan,
	// sidaas darteed db.Query ayaa la isticmaalayaa.
	rows, err := r.db.Query(`
		SELECT
			id,
			booking_id,
			doctor_id,
			patient_name,
			patient_phone,
			medication_id,
			diagnosis,
			dosage,
			instructions,
			quantity,
			status,
			created_at
		FROM prescriptions
		WHERE status = 'pending'
		ORDER BY id DESC
	`)

	// Haddii query-ga fashilmo.
	if err != nil {
		return nil, err
	}

	// Rows-ka waa in la xiraa marka function-ku dhammaado.
	defer rows.Close()

	// Slice lagu kaydinayo prescriptions-ka.
	prescriptions := make(
		[]models.Prescription,
		0,
	)

	// =================================================
	// LOOP THROUGH DATABASE ROWS
	// =================================================
	//
	// rows.Next() wuxuu u gudbaa record-ka xiga.
	//
	// =================================================

	for rows.Next() {

		// Object lagu kaydinayo hal prescription.
		var p models.Prescription

		// Database row → Go struct.
		err := rows.Scan(
			&p.ID,
			&p.BookingID,
			&p.DoctorID,
			&p.PatientName,
			&p.PatientPhone,
			&p.MedicationID,
			&p.Diagnosis,
			&p.Dosage,
			&p.Instructions,
			&p.Quantity,
			&p.Status,
			&p.CreatedAt,
		)

		// Haddii Scan error dhaco.
		if err != nil {
			return nil, err
		}

		// Prescription-ka slice-ka ayaa lagu darayaa.
		prescriptions = append(
			prescriptions,
			p,
		)
	}

	// Waxaa la hubinayaa in error dhacay
	// intii rows-ka la akhrinayay.

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Dhammaan pending prescriptions ayaa la celinayaa.
	return prescriptions, nil
}

// DISPENSE PRESCRIPTIONS

// Method-kan wuxuu dispense-gareynayaa
// prescriptions badan hal transaction gudaheeda.
//
// Flow:
//
// Prescription
//      ↓
// Check status
//      ↓
// Check stock
//      ↓
// Calculate total
//      ↓
// Reduce stock
//      ↓
// Update prescription
//      ↓
// Save pharmacy history
//      ↓
// Commit
//
// Haddii mid ka mid ah uu fashilmo:
//
// → Rollback
//
// =====================================================

func (r *prescriptionRepository) DispensePrescriptions(
	req models.DispensePrescriptionsRequest,
) ([]models.DispensedMedicine, error) {

	// Waxaa muhiim ah in dhammaan prescriptions-ka
	// la dispense-gareeyo hal transaction.

	tx, err := r.db.Begin()

	if err != nil {

		return nil, errors.New(
			"failed to start dispense transaction",
		)
	}

	// Haddii error dhaco ka hor Commit(),
	// transaction-ka waa rollback.
	defer tx.Rollback()

	// Slice lagu kaydinayo medicines-ka
	// si guul leh loo dispense-gareeyay.
	medicines := make(
		[]models.DispensedMedicine,
		0,
	)

	// Request-ku wuxuu keeni karaa
	// prescription IDs badan.
	//
	// Tusaale:
	//
	// [10, 11, 12]
	//
	// Mid kasta ayaa la process-gareynayaa.
	//
	// =================================================

	for _, prescriptionID := range req.PrescriptionIDs {

		// Variables lagu kaydinayo
		// xogta prescription iyo medicine-ka.

		var (
			bookingID    int
			doctorID     int
			patientName  string
			patientPhone string
			medicationID int
			medicine     string
			dosage       string
			price        float64
			quantity     int
			status       string
			stock        int
		)

		// Prescription iyo medication labadaba
		// hal query ayaa lagu helayaa.
		//
		// JOIN:
		//
		// prescriptions
		//       ↓
		// medications
		//
		// FOR UPDATE:
		// wuxuu lock-gareynayaa prescription-ka
		// inta transaction-ku socdo.
		//
		// -------------------------------------------------

		err := tx.QueryRow(`
			SELECT
				p.booking_id,
				p.doctor_id,
				p.patient_name,
				p.patient_phone,
				p.medication_id,
				p.dosage,
				p.quantity,
				p.status,
				m.name,
				m.price,
				m.stock
			FROM prescriptions p
			JOIN medications m
				ON m.id = p.medication_id
			WHERE p.id = $1
			FOR UPDATE
		`,
			// $1 = Prescription ID
			prescriptionID,
		).Scan(
			&bookingID,
			&doctorID,
			&patientName,
			&patientPhone,
			&medicationID,
			&dosage,
			&quantity,
			&status,
			&medicine,
			&price,
			&stock,
		)

		// Haddii prescription-ka la waayo
		// ama database error dhaco.
		if err != nil {

			// Haddii record-ka uusan jirin.
			if errors.Is(err, sql.ErrNoRows) {

				return nil, errors.New(
					"prescription not found",
				)
			}

			return nil, err
		}

		// Haddii prescription hore loo dispense-gareeyay,
		// mar labaad lama dispense-gareyn karo.
		//
		// -------------------------------------------------

		if status == "dispensed" {

			return nil, errors.New(
				"prescription already dispensed",
			)
		}

		// Quantity-ga prescription-ka waa inuu
		// noqdaa number ka weyn 0.

		if quantity <= 0 {

			return nil, errors.New(
				"invalid prescription quantity",
			)
		}

		// Waxaan hubineynaa in stock-ku ku filan yahay
		// quantity-ga prescription-ka.
		//
		// Tusaale:
		//
		// Stock = 10
		// Quantity = 3
		//
		// 10 >= 3 → waa okay.
		//
		// -------------------------------------------------

		if stock < quantity {

			return nil, errors.New(
				"not enough medicine stock",
			)
		}

		// -------------------------------------------------
		// CALCULATE TOTAL
		// -------------------------------------------------
		//
		// Total price:
		//
		// price × quantity
		//
		// Tusaale:
		//
		// Price = $5
		// Quantity = 3
		//
		// Total = $15
		//
		// -------------------------------------------------

		total := price * float64(quantity)

		// -------------------------------------------------
		// UPDATE STOCK
		// -------------------------------------------------
		//
		// Stock-ka ayaa laga jarayaa
		// quantity-ga la dispense-gareeyay.
		//
		// updated_at = NOW()
		// wuxuu kaydinayaa waqtiga update-ka.
		//
		// -------------------------------------------------

		result, err := tx.Exec(`
			UPDATE medications
			SET
				stock = stock - $1,
				updated_at = NOW()
			WHERE
				id = $2
				AND stock >= $1
		`,
			// $1 = quantity
			quantity,

			// $2 = medication ID
			medicationID,
		)

		// Haddii stock update-ku fashilmo.
		if err != nil {

			return nil, errors.New(
				"failed to update medicine stock",
			)
		}

		// Tirada rows-ka la update-gareeyay.
		rowsAffected, err := result.RowsAffected()

		if err != nil {
			return nil, err
		}

		// Haddii 0 rows la update-gareeyay,
		// stock-ku kuma filna ama medication-ku ma jiro.
		if rowsAffected == 0 {

			return nil, errors.New(
				"not enough medicine stock",
			)
		}

		// Prescription status waxaa loo beddelayaa:
		//
		// pending → dispensed
		//
		// AND status <> 'dispensed'
		// wuxuu ka hortagayaa double dispense.
		//
		// -------------------------------------------------

		result, err = tx.Exec(`
			UPDATE prescriptions
			SET status = 'dispensed'
			WHERE
				id = $1
				AND status <> 'dispensed'
		`,
			// $1 = Prescription ID
			prescriptionID,
		)

		// Haddii update-ku fashilmo.
		if err != nil {

			return nil, errors.New(
				"failed to update prescription",
			)
		}

		// Hubinta in prescription-ka la update-gareeyay.
		rowsAffected, err = result.RowsAffected()

		if err != nil {
			return nil, err
		}

		// Haddii 0 rows la update-gareeyay,
		// prescription hore ayaa loo dispense-gareeyay
		// ama lama helin.
		if rowsAffected == 0 {

			return nil, errors.New(
				"prescription already dispensed",
			)
		}

		// Dispense-ka waxaa lagu kaydinayaa
		// pharmacy_dispenses table.
		//
		// Tani waxay sameyneysaa history
		// laga raadin karo mustaqbalka.
		//
		// Waxaa la kaydinayaa:
		//
		// - prescription_id
		// - medication_id
		// - quantity
		// - dispensed_by
		// - created_at
		//
		// -------------------------------------------------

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
			prescriptionID,
			medicationID,
			quantity,
			req.DispensedBy,
		)

		// Haddii history-ga la kaydin waayo.
		if err != nil {

			return nil, errors.New(
				"failed to save pharmacy dispense",
			)
		}

		// Hadda waxaan diyaarineynaa object-ka
		// loo celinayo Service layer-ka.
		//
		// =================================================

		medicines = append(
			medicines,
			models.DispensedMedicine{

				// Prescription information
				PrescriptionID: prescriptionID,

				// Booking information
				BookingID: bookingID,

				// Doctor information
				DoctorID: doctorID,

				// Patient information
				PatientName:  patientName,
				PatientPhone: patientPhone,

				// Medication information
				MedicationID: medicationID,
				Medicine:     medicine,

				// Dosage
				Dosage: dosage,

				// Quantity la dispense-gareeyay
				Quantity: quantity,

				// Hal medicine qiimihiisa
				UnitPrice: price,

				// Price × Quantity
				TotalPrice: total,

				// Status-ka cusub
				Status: "dispensed",

				// Qofka dispense-gareeyay
				DispensedBy: req.DispensedBy,
			},
		)
	}

	// Haddii dhammaan prescription IDs-ka
	// si guul leh loo dispense-gareeyay,
	// transaction-ka waa la commit-gareynayaa.
	//
	// Haddii hal prescription uu fashilmo,
	// function-ku wuxuu return error sameynayaa
	// waxaana defer rollback uu dib u celinayaa
	// dhammaan transaction-ka.
	//
	// -------------------------------------------------

	if err := tx.Commit(); err != nil {

		return nil, errors.New(
			"failed to commit dispense transaction",
		)
	}

	// Dhammaan medicines-kii la dispense-gareeyay
	// ayaa la celinayaa.
	return medicines, nil
}

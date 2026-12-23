package repository

import (
	"clinic-system/models"
	"database/sql"
	"errors"
	"time"
)

// =====================================================
// AUTH REPOSITORY INTERFACE
// =====================================================
//
// AuthRepository wuxuu qeexayaa dhammaan database
// operations-ka Authentication-ka.
//
// Repository Layer-ka ayaa si toos ah ula shaqeeya
// database-ka.
//
// Flow:
//
// Handler
//    ↓
// Service
//    ↓
// AuthRepository
//    ↓
// database/sql
//    ↓
// PostgreSQL
//
// Repository-ku wuxuu qabanayaa:
//
// - SELECT
// - INSERT
// - UPDATE
// - DELETE
//
// Repository-ku ma qabanayo:
//
// ❌ HTTP
// ❌ Gin
// ❌ JSON Response
// ❌ Business Logic-ka Service-ka
//
// =====================================================

type AuthRepository interface {

	// =================================================
	// REGISTER
	// =================================================
	//
	// EmailExists:
	// Wuxuu hubinayaa in email-ka user-ka
	// database-ka hore ugu jiro iyo in kale.
	//
	// true  → email-ku wuu jiraa
	// false → email-ku ma jiro
	//
	// =================================================

	EmailExists(email string) (bool, error)

	// CreateUser:
	// Wuxuu database-ka ku abuurayaa user cusub.
	//
	// passwordHash waa password-ka la hash-gareeyay.
	// Repository-ku password plain text ah ma hash-gareynayo;
	// Service/Helper ayaa taas ka horreeya.
	//
	CreateUser(
		req models.RegisterRequest,
		passwordHash string,
	) error

	// =================================================
	// LOGIN
	// =================================================
	//
	// GetUserByEmail:
	// Email ayuu database-ka ku raadinayaa.
	//
	// Wuxuu soo celinayaa:
	//
	// id
	// passwordHash
	// role
	//
	// Service-ka ayaa markaas password-ka hubinaya.
	//
	// =================================================

	GetUserByEmail(
		email string,
	) (
		id int,
		passwordHash string,
		role string,
		err error,
	)

	// GetUserByID:
	// User ID ayuu database-ka ku raadinayaa.
	//
	// Wuxuu soo celinayaa:
	//
	// id
	// email
	// role
	//
	GetUserByID(
		userID int,
	) (
		id int,
		email string,
		role string,
		err error,
	)

	// =================================================
	// LOGIN OTP
	// =================================================
	//
	// CreateOTP:
	// OTP cusub ayuu database-ka gelinayaa.
	//
	// OTP-ga waxaa lagu kaydinayaa password_resets table.
	//
	// expiresAt wuxuu sheegayaa waqtiga OTP-ga
	// uu dhacayo.
	//
	// =================================================

	CreateOTP(
		email string,
		userID int,
		otp string,
		expiresAt time.Time,
	) error

	// GetLatestOTP:
	// Email-ka ayuu ku raadinayaa OTP-gii ugu dambeeyay.
	//
	// ORDER BY id DESC
	// LIMIT 1
	//
	// wuxuu hubinayaa in OTP-ga ugu dambeeya
	// la soo qaato.
	//
	GetLatestOTP(email string,) (
		otp string,
		expiresAt time.Time,
		err error,
	)

	// GetUserIDAndRole:
	// Email ayuu ku raadinayaa user ID iyo role.
	//
	GetUserIDAndRole(
		email string,
	) (
		userID int,
		role string,
		err error,
	)

	// DeleteOTP:
	// OTP-ga email-kaas la xiriira ayuu
	// database-ka ka tirtirayaa.
	//
	DeleteOTP(
		email string,
	) error

	
	GetUserIDByEmail(
		email string,
	) (int, error)

	// SavePasswordReset:
	// Password reset OTP cusub ayuu database-ka
	// ku kaydinayaa.
	//
	SavePasswordReset(
		email string,
		userID int,
		otp string,
		expiresAt time.Time,
	) error

	// GetPasswordReset:
	// Password reset record-kii ugu dambeeyay
	// ayuu database-ka ka soo qaadanayaa.
	//
	GetPasswordReset(
		email string,
	) (*models.PasswordReset, error)

	// UpdatePassword:
	// User-ka password-kiisa ayuu database-ka
	// ku cusboonaysiinayaa.
	//
	// passwordHash waa password hore loo hash-gareeyay.
	//
	UpdatePassword(
		userID int,
		passwordHash string,
	) error

	// DeletePasswordReset:
	// Password reset OTP-ga email-kaas ayuu
	// database-ka ka tirtirayaa.
	//
	DeletePasswordReset(
		email string,
	) error

	// =================================================
	// LOGOUT
	// =================================================
	//
	// BlacklistToken:
	// Token-ka logout-ka galay ayuu blacklist table
	// ku kaydinayaa.
	//
	BlacklistToken(
		token string,
	) error
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// authRepository waa implementation-ka
// AuthRepository interface.
//
// db:
// Waa database connection-ka.
//
// *sql.DB wuxuu ka yimaadaa database/sql.
//
// =====================================================

type authRepository struct {
	db *sql.DB
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewAuthRepository wuxuu abuuraa AuthRepository.
//
// db ayaa constructor-ka lagu siinayaa.
// Tani waa Dependency Injection.
//
// Tusaale:
//
// authRepo := repository.NewAuthRepository(db)
//
// Kadib Service:
//
// authService := services.NewAuthService(authRepo)
//
// =====================================================

func NewAuthRepository(
	db *sql.DB,
) AuthRepository {

	return &authRepository{
		db: db,
	}
}

// =====================================================
// EMAIL EXISTS
// =====================================================
//
// Method-kan wuxuu hubinayaa haddii email-ka
// database-ka ku jiro.
//
// SQL:
//
// SELECT EXISTS(...)
//
// EXISTS wuxuu soo celinayaa:
//
// true  → email exists
// false → email does not exist
//
// =====================================================

func (r *authRepository) EmailExists(
	email string,
) (bool, error) {

	var exists bool

	// QueryRow wuxuu database-ka ka soo qaadanayaa
	// hal result.
	//
	// Scan wuxuu result-ka ku kaydinayaa
	// variable-ka exists.

	err := r.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE email = $1
		)
	`, email).Scan(&exists)

	return exists, err
}

// =====================================================
// CREATE USER
// =====================================================
//
// Method-kan wuxuu users table-ka ku abuurayaa
// user cusub.
//
// INSERT = database-ka xog cusub gelinaya.
//
// $1, $2, $3 ... waa PostgreSQL parameters.
// Waxay ka caawinayaan in values-ka si ammaan ah
// loogu diro query-ga.
//
// =====================================================

func (r *authRepository) CreateUser(
	req models.RegisterRequest,
	passwordHash string,
) error {

	_, err := r.db.Exec(`
		INSERT INTO users (
			name,
			email,
			password_hash,
			role,
			phone,
			mother_name,
			address
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`,
		req.Name,
		req.Email,
		passwordHash,

		// User-ka register-gareynaya
		// default role-kiisu waa receptionist.
		"receptionist",

		req.Phone,
		req.MotherName,
		req.Address,
	)

	return err
}

// =====================================================
// GET USER BY EMAIL
// =====================================================
//
// Method-kan wuxuu users table-ka ka soo raadinayaa
// user email-kiisa.
//
// Waxaa laga soo qaadanayaa:
//
// id
// password_hash
// role
//
// =====================================================

func (r *authRepository) GetUserByEmail(
	email string,
) (
	int,
	string,
	string,
	error,
) {

	var (
		id           int
		passwordHash string
		role         string
	)

	// SELECT wuxuu database-ka ka soo qaadanayaa
	// user-ka email-kiisa.

	err := r.db.QueryRow(`
		SELECT
			id,
			password_hash,
			role
		FROM users
		WHERE email = $1
	`, email).Scan(
		&id,
		&passwordHash,
		&role,
	)

	// Haddii user-ka aan la helin:
	//
	// sql.ErrNoRows
	//
	// waxaa loo beddelayaa error cad:
	//
	// "invalid credentials"

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", "", errors.New(
				"invalid credentials",
			)
		}

		return 0, "", "", err
	}

	return id, passwordHash, role, nil
}

// =====================================================
// GET USER BY ID
// =====================================================
//
// User ID ayuu database-ka ku raadinayaa.
//
// Waxaa laga soo qaadanayaa:
//
// id
// email
// role
//
// =====================================================

func (r *authRepository) GetUserByID(
	userID int,
) (
	int,
	string,
	string,
	error,
) {

	var (
		id    int
		email string
		role  string
	)

	err := r.db.QueryRow(`
		SELECT
			id,
			email,
			role
		FROM users
		WHERE id = $1
	`, userID).Scan(
		&id,
		&email,
		&role,
	)

	// Haddii user-ka aan la helin.

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", "", errors.New(
				"user not found",
			)
		}

		return 0, "", "", err
	}

	return id, email, role, nil
}

// =====================================================
// CREATE LOGIN OTP
// =====================================================
//
// OTP cusub ayuu password_resets table-ka
// ku gelinayaa.
//
// Waxaa la kaydinayaa:
//
// email
// user_id
// otp
// expires_at
//
// =====================================================

func (r *authRepository) CreateOTP(
	email string,
	userID int,
	otp string,
	expiresAt time.Time,
) error {

	_, err := r.db.Exec(`
		INSERT INTO password_resets (
			email,
			user_id,
			otp,
			expires_at
		)
		VALUES ($1, $2, $3, $4)
	`,
		email,
		userID,
		otp,
		expiresAt,
	)

	return err
}

// =====================================================
// GET LATEST LOGIN OTP
// =====================================================
//
// Email-ka ayuu ku raadinayaa OTP.
//
// ORDER BY id DESC
//     ↓
// Record-ka ugu dambeeyay ayaa marka hore imanaya.
//
// LIMIT 1
//     ↓
// Hal record oo keliya ayaa la soo qaadanayaa.
//
// =====================================================

func (r *authRepository) GetLatestOTP(
	email string,
) (
	string,
	time.Time,
	error,
) {

	var (
		otp       string
		expiresAt time.Time
	)

	err := r.db.QueryRow(`
		SELECT
			otp,
			expires_at
		FROM password_resets
		WHERE email = $1
		ORDER BY id DESC
		LIMIT 1
	`, email).Scan(
		&otp,
		&expiresAt,
	)

	// Haddii OTP aan la helin.

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return "", time.Time{}, errors.New(
				"otp not found",
			)
		}

		return "", time.Time{}, err
	}

	return otp, expiresAt, nil
}

// GET USER ID + ROLE
// Email-ka ayuu ku raadinayaa:
// user ID
// role
// Waxaa isticmaali kara Service-ka marka OTP
// si sax ah loo xaqiijiyo.

func (r *authRepository) GetUserIDAndRole(
	email string,
) (
	int,
	string,
	error,
) {

	var (
		userID int
		role   string
	)

	err := r.db.QueryRow(`
		SELECT
			id,
			role
		FROM users
		WHERE email = $1
	`, email).Scan(
		&userID,
		&role,
	)

	// Haddii user-ka aan la helin.

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", errors.New(
				"user not found",
			)
		}

		return 0, "", err
	}

	return userID, role, nil
}

// DELETE LOGIN OTP
// OTP-ga email-kaas la xiriira ayuu
// password_resets table-ka ka tirtirayaa.
// DELETE = database-ka xog ka saaraya.

func (r *authRepository) DeleteOTP(
	email string,
) error {

	_, err := r.db.Exec(`
		DELETE FROM password_resets
		WHERE email = $1
	`, email)

	return err
}

// GET USER ID BY EMAIL
// Email-ka ayuu ku raadinayaa user ID oo keliya.
// Tani waxaa loo isticmaali karaa
// Forgot Password flow.

func (r *authRepository) GetUserIDByEmail(
	email string,
) (int, error) {

	var userID int

	err := r.db.QueryRow(`
		SELECT id
		FROM users
		WHERE email = $1
	`, email).Scan(&userID)

	// Haddii email-ka database-ka laga waayo.

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New(
				"email not found",
			)
		}

		return 0, err
	}

	return userID, nil
}

// SAVE PASSWORD RESET OTP
// Password reset OTP cusub ayuu
// password_resets table-ka ku kaydinayaa.
// Waxaa la kaydinayaa:
// email
// userID
// OTP
// expiresAt

func (r *authRepository) SavePasswordReset(
	email string,
	userID int,
	otp string,
	expiresAt time.Time,
) error {

	_, err := r.db.Exec(`
		INSERT INTO password_resets (
			email,
			user_id,
			otp,
			expires_at
		)
		VALUES ($1, $2, $3, $4)
	`,
		email,
		userID,
		otp,
		expiresAt,
	)

	return err
}

// =====================================================
// GET PASSWORD RESET
// =====================================================
//
// Email-ka ayuu ku raadinayaa password reset record.
//
// ORDER BY id DESC
//     ↓
// Reset-kii ugu dambeeyay
//
// LIMIT 1
//     ↓
// Hal record
//
// =====================================================

func (r *authRepository) GetPasswordReset(
	email string,
) (*models.PasswordReset, error) {

	// reset waa model-ka lagu kaydinayo
	// database result-ka.

	var reset models.PasswordReset

	err := r.db.QueryRow(`
		SELECT
			id,
			email,
			user_id,
			otp,
			expires_at
		FROM password_resets
		WHERE email = $1
		ORDER BY id DESC
		LIMIT 1
	`, email).Scan(
		&reset.ID,
		&reset.Email,
		&reset.UserID,
		&reset.OTP,
		&reset.ExpiresAt,
	)

	// Haddii password reset record aan la helin.

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New(
				"otp not found",
			)
		}

		return nil, err
	}

	// Pointer ayaa loo celinayaa.
	return &reset, nil
}

// =====================================================
// UPDATE PASSWORD
// =====================================================
//
// User-ka password_hash ayuu ku cusboonaysiinayaa.
//
// UPDATE = database record hore u jiray wax ka beddel.
//
// WHERE id = $2
//     ↓
// User-ka ID-gaas leh oo keliya ayaa la beddelayaa.
//
// =====================================================

func (r *authRepository) UpdatePassword(
	userID int,
	passwordHash string,
) error {

	result, err := r.db.Exec(`
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
	`,
		passwordHash,
		userID,
	)

	// Haddii SQL query-gu error keeno.

	if err != nil {
		return err
	}

	// RowsAffected wuxuu sheegaya inta row
	// la update-gareeyay.

	rows, err := result.RowsAffected()

	if err != nil {
		return err
	}

	// Haddii 0 rows la update-gareeyay,
	// waxay ka dhigan tahay user-kaas inuusan jirin.

	if rows == 0 {
		return errors.New(
			"user not found",
		)
	}

	return nil
}

// =====================================================
// DELETE PASSWORD RESET
// =====================================================
//
// Password reset OTP-ga email-kaas ayuu
// database-ka ka tirtirayaa.
//
// =====================================================

func (r *authRepository) DeletePasswordReset(
	email string,
) error {

	_, err := r.db.Exec(`
		DELETE FROM password_resets
		WHERE email = $1
	`, email)

	return err
}

// =====================================================
// BLACKLIST TOKEN
// =====================================================
//
// Logout marka la sameeyo:
//
// Token-ka waxaa lagu kaydinayaa
// token_blacklist table.
//
// ON CONFLICT (token) DO NOTHING
//     ↓
// Haddii token-ka horey blacklist ugu jiray,
// error ma keenayo; waxba ma sameynayo.
//
// =====================================================

func (r *authRepository) BlacklistToken(
	token string,
) error {

	_, err := r.db.Exec(`
		INSERT INTO token_blacklist (token)
		VALUES ($1)
		ON CONFLICT (token) DO NOTHING
	`,
		token,
	)

	return err
}

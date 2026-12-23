package services

import (
	config "clinic-system/infra"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// CHECK RESET OTP

// ============================================================
// 🔐 CHECK RESET OTP
// ============================================================
// Shaqada function-kan:
//
// 1. Email-ka database-ka ka raadi
// 2. Soo qaado OTP-ga ugu dambeeyay
// 3. Hubi inuu waqtigiisu dhammaan
// 4. Hubi in OTP-ga user-ku soo diray uu sax yahay
//
// Return:
// nil   → OTP waa sax
// error → OTP waa khaldan yahay / dhacay / lama helin
// ============================================================

func CheckResetOTP(email string, otp string) error {

	// ========================================================
	// 📦 STEP 1: VARIABLES
	// ========================================================
	// dbOTP → OTP-ga database-ka ku jira
	//
	// expires → waqtiga OTP-ga uu dhacayo

	var dbOTP string
	var expires time.Time

	// ========================================================
	// 🗄️ STEP 2: DATABASE KA SOO QAADO OTP
	// ========================================================
	// password_resets table ayaan ka raadinaynaa:
	//
	// otp
	// expires_at
	//
	// WHERE email=$1
	// → email-ka user-ka ayaa lagu raadinayaa.
	//
	// ORDER BY id DESC
	// → OTP-ga ugu dambeeyay ayaa la qaadanayaa.
	//
	// LIMIT 1
	// → Hal OTP oo keliya ayaa la soo qaadanayaa.

	err := config.DB.QueryRow(`
		SELECT otp, expires_at

		FROM password_resets

		WHERE email=$1

		ORDER BY id DESC

		LIMIT 1
	`,
		email,
	).Scan(

		// Database OTP
		&dbOTP,

		// OTP expiry time
		&expires,
	)

	// ========================================================
	// ❌ STEP 3: OTP LA HELI WAAYAY
	// ========================================================
	// Haddii email-ka uusan lahayn OTP,
	// ama database query-ga uu fashilmo.

	if err != nil {

		return errors.New("OTP not found")
	}

	// ========================================================
	// ⏰ STEP 4: HUBI OTP-GA INUU DHACAY
	// ========================================================
	// time.Now()
	// → waqtiga hadda.
	//
	// expires
	// → waqtigii OTP-gu dhacayay.
	//
	// Haddii:
	//
	// hadda > expires
	//
	// OTP-ga waa dhacay.

	if time.Now().After(expires) {

		return errors.New("OTP expired")
	}

	// ========================================================
	// 🔑 STEP 5: HUBI OTP-GA USER-KU SOO DIRAY
	// ========================================================
	// dbOTP
	// → OTP-ga database-ka ku jira.
	//
	// otp
	// → OTP-ga user-ku soo geliyay.
	//
	// Labada waa inay isku mid noqdaan.

	if dbOTP != otp {

		return errors.New("Wrong OTP")
	}

	// ========================================================
	// ✅ STEP 6: OTP WAA SAX
	// ========================================================
	// Haddii function-ku gaaro halkan:
	//
	// ✅ OTP waa la helay
	// ✅ Waqtigiisu ma dhammaan
	// ✅ OTP-ga user-ku keenay waa sax
	//
	// nil = error ma jiro

	return nil
}

// UPDATE PASSWORD AFTER VERIFY

// ============================================================
// 🔐 UPDATE PASSWORD
// ============================================================
// Shaqada function-kan:
//
// 1. Password-ka cusub qaado
// 2. Hash garee password-ka
// 3. User-ka email-ka ku raadi
// 4. password_hash database-ka ku beddel
//
// Return:
// nil   → password-ka waa la beddelay
// error → wax baa fashilmay
// ============================================================

func UpdatePassword(email string, password string) error {

	// ========================================================
	// 🔒 STEP 1: PASSWORD HASH
	// ========================================================
	// Password-ka plain text ah:
	//
	// password = "123456"
	//
	// waxaa loo beddelayaa hash:
	//
	// $2a$10$............
	//
	// Password-ka plain text database-ka laguma kaydinayo.
	//
	// bcrypt.GenerateFromPassword()
	// → password-ka wuxuu ka sameynayaa secure hash.

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	// ========================================================
	// ❌ STEP 2: HASH ERROR
	// ========================================================
	// Haddii bcrypt-ku password-ka hash gareyn waayo,
	// function-ku error ayuu celinayaa.

	if err != nil {

		return err
	}

	// ========================================================
	// 🗄️ STEP 3: DATABASE UPDATE
	// ========================================================
	// users table ayaan password-ka ka beddelaynaa.
	//
	// password_hash = hash-ka cusub
	//
	// WHERE email=$2
	// → User-ka waxaa lagu raadinayaa email-kiisa.

	_, err = config.DB.Exec(`
		UPDATE users

		SET password_hash=$1

		WHERE email=$2
	`,
		string(hash), // $1 → password hash cusub
		email,        // $2 → email-ka user-ka
	)

	// ========================================================
	// ❌ STEP 4: DATABASE ERROR
	// ========================================================
	// Haddii UPDATE database-ka uu fashilmo,
	// error ayaa la celinayaa.

	if err != nil {

		return err
	}

	// ========================================================
	// ✅ STEP 5: SUCCESS
	// ========================================================
	// Haddii aan error jirin:
	//
	// Password-ka cusub database-ka waa lagu kaydiyay.

	return nil
}

package utils

import (
	config "clinic-system/infra"
	"errors"
	"time"
)

func Register(name, email, password, phone, motherName, address string) error {

	var exists bool

	err := config.DB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)
	`, email).Scan(&exists)

	if err != nil {
		return err
	}

	if exists {
		return errors.New("email already exists")
	}

	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	_, err = config.DB.Exec(`
		INSERT INTO users(name, email, password_hash, role, phone, mother_name, address)
		VALUES($1,$2,$3,$4,$5,$6,$7)
	`, name, email, hash, "Receptionist", phone, motherName, address)

	return err
}
func Login(email, password string) error {

	var id int
	var hash string

	err := config.DB.QueryRow(`
		SELECT id, password_hash FROM users WHERE email=$1
	`, email).Scan(&id, &hash)

	if err != nil {
		return errors.New("invalid credentials")
	}

	if !CheckPassword(hash, password) {
		return errors.New("invalid credentials")
	}

	otp := GenerateOTP()

	_, err = config.DB.Exec(`
		INSERT INTO password_resets(email, user_id, otp, expires_at)
		VALUES($1,$2,$3,$4)
	`, email, id, otp, time.Now().Add(10*time.Minute))

	if err != nil {
		return err
	}

	return SendOTPEmail(email, otp)
}
func VerifyOTP(email string, otp string) (string, string, error) {

	var dbOTP string
	var expiresAt time.Time
	var userID int
	var role string

	err := config.DB.QueryRow(`
		SELECT otp, expires_at
		FROM password_resets
		WHERE email=$1
		ORDER BY id DESC
		LIMIT 1
	`, email).Scan(&dbOTP, &expiresAt)

	if err != nil {
		return "", "", errors.New("otp not found")
	}

	if time.Now().After(expiresAt) {
		return "", "", errors.New("otp expired")
	}

	if dbOTP != otp {
		return "", "", errors.New("invalid otp")
	}

	err = config.DB.QueryRow(`
		SELECT id, role FROM users WHERE email=$1
	`, email).Scan(&userID, &role)

	if err != nil {
		return "", "", errors.New("user not found")
	}

	access, err := GenerateAccessToken(userID, role)
	if err != nil {
		return "", "", err
	}

	refresh, err := GenerateRefreshToken(userID)
	if err != nil {
		return "", "", err
	}

	_, _ = config.DB.Exec(`
		DELETE FROM password_resets WHERE email=$1
	`, email)

	return access, refresh, nil
}

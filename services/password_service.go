package services

import (
	"errors"
	"strings"
	"time"

	utils "clinic-system/helpers"
	"clinic-system/repository"
)

// =====================================================
// PASSWORD SERVICE
// =====================================================

type PasswordService struct {
	repo repository.AuthRepository
}

// =====================================================
// CONSTRUCTOR
// =====================================================

func NewPasswordService(
	repo repository.AuthRepository,
) *PasswordService {

	return &PasswordService{
		repo: repo,
	}
}

// =====================================================
// FORGOT PASSWORD
// POST /auth/forgot-password
// =====================================================

func (s *PasswordService) ForgotPassword(
	email string,
) error {

	// -------------------------------------------------
	// CLEAN EMAIL
	// -------------------------------------------------

	email = strings.TrimSpace(
		strings.ToLower(email),
	)

	if email == "" {
		return errors.New("email is required")
	}

	// -------------------------------------------------
	// FIND USER
	// -------------------------------------------------

	userID, err := s.repo.GetUserIDByEmail(email)

	if err != nil {
		return errors.New("email not found")
	}

	// -------------------------------------------------
	// GENERATE OTP
	// -------------------------------------------------

	otp := utils.GenerateOTP()

	// OTP expires after 10 minutes
	expiresAt := time.Now().Add(
		10 * time.Minute,
	)

	// -------------------------------------------------
	// DELETE OLD OTP
	// -------------------------------------------------

	// Remove any previous reset OTP.
	// We ignore the error because there may be
	// no previous OTP for this email.
	_ = s.repo.DeletePasswordReset(email)

	// -------------------------------------------------
	// SAVE NEW OTP
	// -------------------------------------------------

	if err := s.repo.SavePasswordReset(
		email,
		userID,
		otp,
		expiresAt,
	); err != nil {

		return errors.New(
			"failed to save reset otp",
		)
	}

	// -------------------------------------------------
	// SEND OTP EMAIL
	// -------------------------------------------------

	if err := utils.SendOTPEmail(
		email,
		otp,
	); err != nil {

		// If email sending fails, remove the OTP
		// so the user cannot use an OTP they never received.
		_ = s.repo.DeletePasswordReset(email)

		return errors.New(
			"failed to send reset otp",
		)
	}

	return nil
}

// =====================================================
// VERIFY RESET OTP
// POST /auth/verify-reset-otp
// =====================================================

func (s *PasswordService) VerifyResetOTP(
	email string,
	otp string,
) error {

	// -------------------------------------------------
	// CLEAN INPUT
	// -------------------------------------------------

	email = strings.TrimSpace(
		strings.ToLower(email),
	)

	otp = strings.TrimSpace(otp)

	// -------------------------------------------------
	// VALIDATION
	// -------------------------------------------------

	if email == "" {
		return errors.New("email is required")
	}

	if otp == "" {
		return errors.New("otp is required")
	}

	// -------------------------------------------------
	// GET RESET OTP
	// -------------------------------------------------

	reset, err := s.repo.GetPasswordReset(email)

	if err != nil {
		return errors.New("otp not found")
	}

	// -------------------------------------------------
	// CHECK EXPIRY
	// -------------------------------------------------

	if time.Now().After(reset.ExpiresAt) {

		// Delete expired OTP
		_ = s.repo.DeletePasswordReset(email)

		return errors.New("otp expired")
	}

	// -------------------------------------------------
	// CHECK OTP
	// -------------------------------------------------

	if reset.OTP != otp {
		return errors.New("wrong otp")
	}

	// -------------------------------------------------
	// OTP IS VALID
	// -------------------------------------------------

	return nil
}

// =====================================================
// RESET PASSWORD
// POST /auth/reset-password
// =====================================================

func (s *PasswordService) ResetPassword(
	email string,
	otp string,
	newPassword string,
) error {

	// -------------------------------------------------
	// CLEAN INPUT
	// -------------------------------------------------

	email = strings.TrimSpace(
		strings.ToLower(email),
	)

	otp = strings.TrimSpace(otp)

	newPassword = strings.TrimSpace(
		newPassword,
	)

	// -------------------------------------------------
	// VALIDATION
	// -------------------------------------------------

	if email == "" {
		return errors.New("email is required")
	}

	if otp == "" {
		return errors.New("otp is required")
	}

	if newPassword == "" {
		return errors.New("new password is required")
	}

	if len(newPassword) < 6 {
		return errors.New(
			"password must be at least 6 characters",
		)
	}

	// -------------------------------------------------
	// GET RESET OTP
	// -------------------------------------------------

	reset, err := s.repo.GetPasswordReset(email)

	if err != nil {
		return errors.New("otp not found")
	}

	// -------------------------------------------------
	// CHECK EXPIRY
	// -------------------------------------------------

	if time.Now().After(reset.ExpiresAt) {

		// Delete expired OTP
		_ = s.repo.DeletePasswordReset(email)

		return errors.New("otp expired")
	}

	// -------------------------------------------------
	// CHECK OTP
	// -------------------------------------------------

	if reset.OTP != otp {
		return errors.New("wrong otp")
	}

	// -------------------------------------------------
	// HASH NEW PASSWORD
	// -------------------------------------------------

	passwordHash, err := utils.HashPassword(
		newPassword,
	)

	if err != nil {
		return errors.New(
			"failed to hash password",
		)
	}

	// -------------------------------------------------
	// UPDATE PASSWORD
	// -------------------------------------------------

	if err := s.repo.UpdatePassword(
		reset.UserID,
		passwordHash,
	); err != nil {

		return errors.New(
			"failed to update password",
		)
	}

	// -------------------------------------------------
	// DELETE USED OTP
	// -------------------------------------------------

	if err := s.repo.DeletePasswordReset(
		email,
	); err != nil {

		return errors.New(
			"failed to delete reset otp",
		)
	}

	// -------------------------------------------------
	// SUCCESS
	// -------------------------------------------------

	return nil
}

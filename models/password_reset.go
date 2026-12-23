package models

import "time"

type PasswordReset struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	UserID    int       `json:"user_id"`
	OTP       string    `json:"otp"`
	ExpiresAt time.Time `json:"expires_at"`
}

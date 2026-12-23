package utils

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

// =====================================================
// SEND BOOKING EMAIL
// =====================================================

func SendBookingEmail(
	to string,
	doctor string,
	appointmentTime string,
) error {

	email := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")
	host := os.Getenv("SMTP_HOST")

	port := 587

	if host == "" {
		host = "smtp.gmail.com"
	}

	if email == "" || password == "" {
		return fmt.Errorf("SMTP credentials are missing")
	}

	m := gomail.NewMessage()

	m.SetHeader("From", email)
	m.SetHeader("To", to)
	m.SetHeader(
		"Subject",
		"Booking Confirmation",
	)

	body := fmt.Sprintf(
		`Hello,

Your clinic appointment has been successfully booked.

Doctor: Dr. %s
Appointment Time: %s

Thank you for choosing our clinic.

Clinic System`,
		doctor,
		appointmentTime,
	)

	m.SetBody("text/plain", body)

	d := gomail.NewDialer(
		host,
		port,
		email,
		password,
	)

	return d.DialAndSend(m)
}

// =====================================================
// SEND OTP EMAIL
// =====================================================

func SendOTPEmail(
	to string,
	otp string,
) error {

	email := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")
	host := os.Getenv("SMTP_HOST")

	port := 587

	if host == "" {
		host = "smtp.gmail.com"
	}

	if email == "" || password == "" {
		return fmt.Errorf("SMTP credentials are missing")
	}

	m := gomail.NewMessage()

	m.SetHeader("From", email)
	m.SetHeader("To", to)

	m.SetHeader(
		"Subject",
		"Clinic System - Password Reset OTP",
	)

	body := fmt.Sprintf(
		`Hello,

You requested to reset your Clinic System password.

Your OTP code is:

%s

This OTP will expire in 10 minutes.

If you did not request a password reset, please ignore this email.

Thank you,

Clinic System`,
		otp,
	)

	m.SetBody("text/plain", body)

	d := gomail.NewDialer(
		host,
		port,
		email,
		password,
	)

	return d.DialAndSend(m)
}

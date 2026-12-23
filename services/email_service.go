package services

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

func SendBookingEmail(to, doctor, appointmentTime string) error {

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

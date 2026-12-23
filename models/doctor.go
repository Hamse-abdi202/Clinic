package models

type Doctor struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Specialization string `json:"specialization"`
	Phone          string `json:"phone"`
}

// CREATE
type CreateDoctorRequest struct {
	Name           string `json:"name" binding:"required"`
	Specialization string `json:"specialization" binding:"required"`
	Phone          string `json:"phone" binding:"required"`
}

// DASHBOARD
type DoctorDashboard struct {
	Patients int `json:"patients"`
	Bookings int `json:"bookings"`
}

// STATS
type DoctorStats struct {
	Patients int `json:"patients"`
	Bookings int `json:"bookings"`
}

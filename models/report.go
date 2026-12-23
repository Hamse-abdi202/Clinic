package models

// =====================================================
// REPORT REQUEST
// =====================================================
//
// Query parameters:
// GET /reports?period=daily
// GET /reports?period=weekly
// GET /reports?period=monthly
// GET /reports?period=yearly
// GET /reports?period=range&from=2026-08-01&to=2026-08-28
// GET /reports?period=all
//
// =====================================================

type ReportRequest struct {
	Period string `json:"period"`
	From   string `json:"from"`
	To     string `json:"to"`
}

// =====================================================
// REPORT
// =====================================================
//
// Xogta report-ka ee frontend-ka loo dirayo.
// =====================================================

type Report struct {
	Patients int `json:"patients"`

	Doctors int `json:"doctors"`

	Bookings int `json:"bookings"`

	Lab int `json:"lab"`

	Pharmacy int `json:"pharmacy"`

	Medications int `json:"medications"`

	TotalPayments float64 `json:"total_payments"`

	Paid float64 `json:"paid"`

	Balance float64 `json:"balance"`
}

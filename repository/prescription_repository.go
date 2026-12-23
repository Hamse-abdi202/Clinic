package repository

import (
	"database/sql"
	"fmt"

	"clinic-system/models"
)

// =====================================================
// REPORT REPOSITORY
// =====================================================
//
// ReportRepository waa interface-ka qeexaya
// database operation-ka Report.
//
// Repository layer-ku wuxuu mas'uul ka yahay:
// - In database-ka laga soo akhriyo report data
// - In la sameeyo SQL queries
// - In xogta database-ka lagu buuxiyo models.Report
//
// Flow:
//
// ReportHandler
//       ↓
// ReportService
//       ↓
// ReportRepository
//       ↓
// PostgreSQL
//
// =====================================================

type ReportRepository interface {

	// -------------------------------------------------
	// GET REPORT
	// -------------------------------------------------
	//
	// Wuxuu database-ka kasoo qaadayaa
	// dhammaan xogta report-ka.
	//
	// req wuxuu wataa:
	//
	// - Period
	// - From
	// - To
	//
	GetReport(req models.ReportRequest) (*models.Report, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// reportRepository waa implementation-ka
// ReportRepository interface.
//
// db *sql.DB:
// Waa database connection-ka PostgreSQL.
//
// =====================================================

type reportRepository struct {
	db *sql.DB
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewReportRepository wuxuu abuuraa
// reportRepository.
//
// Database connection-ka ayaa lagu siinayaa
// repository-ga.
//
// =====================================================

func NewReportRepository(db *sql.DB) ReportRepository {

	return &reportRepository{
		db: db,
	}
}

// =====================================================
// GET REPORT
// =====================================================
//
// Method-kan wuxuu kasoo qaadayaa database-ka
// statistics-ka Clinic System.
//
// Report-ku wuxuu ka kooban yahay:
//
// 1. Patients
// 2. Doctors
// 3. Bookings
// 4. Lab
// 5. Pharmacy
// 6. Medications
// 7. Payments
// 8. Balance
//
// Period-ka ayaa go'aaminaya
// waqtiga xogta la tirinayo.
//
// =====================================================

func (r *reportRepository) GetReport(
	req models.ReportRequest,
) (*models.Report, error) {

	// Object lagu kaydinayo dhammaan
	// report information-ka.
	var report models.Report

	// =================================================
	// PATIENTS
	// =================================================
	//
	// Waxaan tirineynaa patients-ka
	// ku jira patients table.
	//
	// COUNT(*):
	// wuxuu tirinayaa records-ka.
	//
	// buildReportFilter():
	// wuxuu sameynayaa filter-ka waqtiga.
	//
	// Tusaale:
	//
	// daily  → maanta
	// weekly → 7 maalmood
	// monthly → bishan
	// yearly → sanadkan
	// range → from/to
	// all → dhammaan
	//
	// =================================================

	query := `
		SELECT COUNT(*)
		FROM public.patients
		WHERE ` + buildReportFilter(
		req.Period,
		"created_at",
		req.From,
		req.To,
	)

	// QueryRow waxaa loo isticmaalaa
	// sababtoo ah COUNT(*) wuxuu soo celinayaa hal value.
	err := r.db.QueryRow(query).Scan(
		&report.Patients,
	)

	// Haddii database query-ga error keeno.
	if err != nil {
		return nil, err
	}

	// =================================================
	// DOCTORS
	// =================================================
	//
	// Doctors oo dhan ayaa la tirinayaa.
	//
	// Halkan period filter lama isticmaalin.
	//
	// Sidaas darteed report-ku wuxuu muujinayaa
	// tirada guud ee doctors-ka database-ka ku jira.
	//
	// =================================================

	err = r.db.QueryRow(`
		SELECT COUNT(*)
		FROM public.doctors
	`).Scan(
		&report.Doctors,
	)

	// Haddii query-ga fashilmo.
	if err != nil {
		return nil, err
	}

	// =================================================
	// BOOKINGS
	// =================================================
	//
	// Waxaan tirineynaa bookings-ka
	// iyadoo lagu saleynayo period-ka la doortay.
	//
	// =================================================

	query = `
		SELECT COUNT(*)
		FROM public.bookings
		WHERE ` + buildReportFilter(
		req.Period,
		"created_at",
		req.From,
		req.To,
	)

	// COUNT(*) → report.Bookings
	err = r.db.QueryRow(query).Scan(
		&report.Bookings,
	)

	if err != nil {
		return nil, err
	}

	// =================================================
	// LAB
	// =================================================
	//
	// Waxaan tirineynaa lab requests-ka
	// ku jira period-ka la doortay.
	//
	// Table:
	//
	// lab_requests
	//
	// =================================================

	query = `
		SELECT COUNT(*)
		FROM public.lab_requests
		WHERE ` + buildReportFilter(
		req.Period,
		"created_at",
		req.From,
		req.To,
	)

	// Tirada lab requests → report.Lab
	err = r.db.QueryRow(query).Scan(
		&report.Lab,
	)

	if err != nil {
		return nil, err
	}

	// =================================================
	// PHARMACY
	// =================================================
	//
	// Waxaan tirineynaa pharmacy dispense records-ka
	// ee ku jira period-ka la doortay.
	//
	// Table:
	//
	// pharmacy_dispenses
	//
	// =================================================

	query = `
		SELECT COUNT(*)
		FROM public.pharmacy_dispenses
		WHERE ` + buildReportFilter(
		req.Period,
		"created_at",
		req.From,
		req.To,
	)

	// Tirada pharmacy dispenses → report.Pharmacy
	err = r.db.QueryRow(query).Scan(
		&report.Pharmacy,
	)

	if err != nil {
		return nil, err
	}

	// =================================================
	// MEDICATIONS
	// =================================================
	//
	// Waxaan tirineynaa dhammaan medications-ka
	// database-ka ku jira.
	//
	// Sida Doctors-ka oo kale,
	// period filter lama isticmaalin.
	//
	// =================================================

	err = r.db.QueryRow(`
		SELECT COUNT(*)
		FROM public.medications
	`).Scan(
		&report.Medications,
	)

	if err != nil {
		return nil, err
	}

	// =================================================
	// PAYMENTS
	// =================================================
	//
	// Halkan waxaan sameyneynaa laba calculation:
	//
	// 1. SUM(final_amount)
	// 2. SUM(paid_amount)
	//
	// final_amount:
	// Lacagta guud ee payment-ka kadib
	// discount/GST calculation.
	//
	// paid_amount:
	// Lacagta bukaanku bixiyay.
	//
	// COALESCE(..., 0):
	// Haddii aysan jirin payment records,
	// SUM() wuxuu noqon karaa NULL.
	//
	// COALESCE wuxuu NULL ka dhigaa 0.
	//
	// =================================================

	query = `
		SELECT
			COALESCE(SUM(final_amount), 0),
			COALESCE(SUM(paid_amount), 0)
		FROM public.payments
		WHERE ` + buildReportFilter(
		req.Period,
		"created_at",
		req.From,
		req.To,
	)

	// Labada SUM waxaa lagu kaydinayaa:
	//
	// TotalPayments
	// Paid
	//
	err = r.db.QueryRow(query).Scan(
		&report.TotalPayments,
		&report.Paid,
	)

	if err != nil {
		return nil, err
	}

	// =================================================
	// BALANCE
	// =================================================
	//
	// Balance waa lacagta weli ka dhiman.
	//
	// Formula:
	//
	// Balance = Total Payments - Paid
	//
	// Tusaale:
	//
	// TotalPayments = 1000
	// Paid          = 700
	//
	// Balance = 300
	//
	// =================================================

	report.Balance =
		report.TotalPayments - report.Paid

	// Report-ka oo dhammeystiran ayaa la celinayaa.
	return &report, nil
}

// =====================================================
// REPORT FILTER
// =====================================================
//
// Function-kan wuxuu dhisaa SQL WHERE condition
// iyadoo ku saleysan report period.
//
// Periods-ka la taageerayo:
//
// daily
// weekly
// monthly
// yearly
// range
// all
//
// column:
// waa database column-ka taariikhda,
// tusaale:
//
// created_at
//
// from/to:
// waxaa loo isticmaalaa period = range.
//
// =====================================================

func buildReportFilter(
	period string,
	column string,
	from string,
	to string,
) string {

	// switch wuxuu eegayaa period-ka
	// user-ku doortay.
	switch period {

	// =================================================
	// DAILY
	// =================================================
	//
	// Waxaa la soo qaadayaa records-ka maanta.
	//
	// CURRENT_DATE:
	// waa taariikhda maanta ee PostgreSQL.
	//
	// DATE(created_at):
	// wuxuu ka saarayaa waqtiga,
	// wuxuuna qaadanayaa date-ka oo keliya.
	//
	// =================================================

	case "daily":

		return fmt.Sprintf(
			"DATE(%s) = CURRENT_DATE",
			column,
		)

	// =================================================
	// WEEKLY
	// =================================================
	//
	// Waxaa la tirinayaa:
	//
	// maanta
	// +
	// 6 maalmood oo ka horreeya
	//
	// Taasi waxay sameyneysaa 7 maalmood.
	//
	// =================================================

	case "weekly":

		return fmt.Sprintf(
			`%s >= CURRENT_DATE - INTERVAL '6 days'
			 AND %s < CURRENT_DATE + INTERVAL '1 day'`,
			column,
			column,
		)

	// =================================================
	// MONTHLY
	// =================================================
	//
	// Waxaa la qaadanayaa:
	//
	// bilowga bishan
	// ilaa
	// bilowga bisha xigta.
	//
	// DATE_TRUNC('month', CURRENT_DATE):
	// wuxuu helayaa bilowga bishan.
	//
	// =================================================

	case "monthly":

		return fmt.Sprintf(
			`%s >= DATE_TRUNC('month', CURRENT_DATE)
			 AND %s < DATE_TRUNC('month', CURRENT_DATE)
			     + INTERVAL '1 month'`,
			column,
			column,
		)

	// =================================================
	// YEARLY
	// =================================================
	//
	// Waxaa la qaadanayaa:
	//
	// bilowga sanadkan
	// ilaa
	// bilowga sanadka xiga.
	//
	// =================================================

	case "yearly":

		return fmt.Sprintf(
			`%s >= DATE_TRUNC('year', CURRENT_DATE)
			 AND %s < DATE_TRUNC('year', CURRENT_DATE)
			     + INTERVAL '1 year'`,
			column,
			column,
		)

	// =================================================
	// RANGE
	// =================================================
	//
	// User-ku wuxuu siinayaa:
	//
	// from = taariikhda bilowga
	// to   = taariikhda dhammaadka
	//
	// Tusaale:
	//
	// from = 2026-08-01
	// to   = 2026-08-30
	//
	// Query-gu wuxuu qaadanayaa records-ka
	// laga bilaabo from 00:00:00
	// ilaa ka hor maalinta ka dambeysa to.
	//
	// =================================================

	case "range":

		return fmt.Sprintf(
			`%s >= '%s 00:00:00'
			 AND %s < ('%s'::date + INTERVAL '1 day')`,
			column,
			from,
			column,
			to,
		)

	// =================================================
	// ALL
	// =================================================
	//
	// 1=1 waa condition mar walba TRUE ah.
	//
	// Sidaas darteed:
	//
	// WHERE 1=1
	//
	// waxay ka dhigan tahay in dhammaan records-ka
	// la soo qaado.
	//
	// =================================================

	case "all":

		return "1=1"

	// =================================================
	// DEFAULT
	// =================================================
	//
	// Haddii period aan la aqoon,
	// function-ku wuxuu default ahaan
	// u isticmaalayaa daily.
	//
	// Taas macnaheedu waa:
	//
	// maanta.
	//
	// =================================================

	default:

		return fmt.Sprintf(
			"DATE(%s) = CURRENT_DATE",
			column,
		)
	}
}

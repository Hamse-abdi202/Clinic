package services

import (
	"errors"
	"time"

	"clinic-system/models"
	"clinic-system/repository"
)

// =====================================================
// REPORT SERVICE
// =====================================================
//
// Interface-kan wuxuu qeexayaa shaqada uu
// Report Service qaban karo.
//
// Flow:
//
// Report Handler
//      ↓
// Report Service
//      ↓
// Report Repository
//      ↓
// database/sql
//      ↓
// PostgreSQL
//
// Service-ku wuxuu qabtaa:
// 1. Validation
// 2. Date validation
// 3. Business logic
// 4. Repository calls
// 5. Balance calculation
//
// Service-ku MA qabto:
// ❌ Gin
// ❌ HTTP Response
// ❌ JSON Response
// ❌ SQL Query
//
// =====================================================

type ReportService interface {

	// Soo saar report iyadoo la adeegsanayo
	// ReportRequest.
	GetReport(
		req models.ReportRequest,
	) (*models.Report, error)
}

// =====================================================
// IMPLEMENTATION
// =====================================================
//
// reportService waa implementation-ka
// ReportService interface.
//
// repository:
// Waa ReportRepository-ka Service-ku isticmaalo
// si uu database-ka uga soo qaado report-ka.
//
// =====================================================

type reportService struct {
	repository repository.ReportRepository
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewReportService wuxuu abuuraa Report Service.
//
// Repository ayaa constructor-ka lagu siinayaa.
// Tani waa Dependency Injection.
//
// Tusaale:
//
// reportRepo := repository.NewReportRepository(db)
//
// reportService := services.NewReportService(
//     reportRepo,
// )
//
// =====================================================

func NewReportService(
	repository repository.ReportRepository,
) ReportService {

	return &reportService{
		repository: repository,
	}
}

// =====================================================
// GET REPORT
// =====================================================
//
// Method-kan wuxuu soo saaraya report.
//
// Report-ka wuxuu taageerayaa:
//
// daily
// weekly
// monthly
// yearly
// all
// range
//
// Haddii "range" la isticmaalo,
// From iyo To dates waa required.
//
// =====================================================

func (s *reportService) GetReport(
	req models.ReportRequest,
) (*models.Report, error) {

	// =================================================
	// VALIDATE PERIOD
	// =================================================
	//
	// switch wuxuu hubinayaa Report Period-ka
	// user-ku soo diray.
	//
	// Tusaale:
	//
	// period=daily
	// period=weekly
	// period=monthly
	// period=yearly
	// period=all
	// period=range
	//
	// =================================================

	switch req.Period {

	// -------------------------------------------------
	// DAILY
	// -------------------------------------------------
	//
	// Report-ka maanta.
	//

	case "daily":

	// -------------------------------------------------
	// WEEKLY
	// -------------------------------------------------
	//
	// Report-ka toddobaadka.
	//

	case "weekly":

	// -------------------------------------------------
	// MONTHLY
	// -------------------------------------------------
	//
	// Report-ka bisha.
	//

	case "monthly":

	// -------------------------------------------------
	// YEARLY
	// -------------------------------------------------
	//
	// Report-ka sanadka.
	//

	case "yearly":

	// -------------------------------------------------
	// ALL
	// -------------------------------------------------
	//
	// Report-ka dhammaan xogta.
	//

	case "all":

	// -------------------------------------------------
	// RANGE
	// -------------------------------------------------
	//
	// Range wuxuu ka dhigan yahay:
	//
	// From Date → To Date
	//
	// Tusaale:
	//
	// from=2026-01-01
	// to=2026-01-31
	//
	// =================================================

	case "range":

		// ---------------------------------------------
		// Hubi in From iyo To labaduba jiraan.
		// ---------------------------------------------

		if req.From == "" || req.To == "" {
			return nil, errors.New(
				"from and to dates are required",
			)
		}

		// =============================================
		// PARSE FROM DATE
		// =============================================
		//
		// time.Parse() wuxuu string date ah
		// u beddelayaa time.Time.
		//
		// Format-ka:
		//
		// "2006-01-02"
		//
		// wuxuu ka dhigan yahay:
		//
		// YYYY-MM-DD
		//
		// Tusaale:
		//
		// "2026-01-15"
		//
		// =============================================

		fromDate, err := time.Parse(
			"2006-01-02",
			req.From,
		)

		// ---------------------------------------------
		// Haddii From date aanu sax ahayn,
		// error ayaa la soo celinayaa.
		//
		// Tusaale:
		//
		// "2026-99-50" ❌
		// ---------------------------------------------

		if err != nil {
			return nil, errors.New(
				"invalid from date",
			)
		}

		// =============================================
		// PARSE TO DATE
		// =============================================
		//
		// To date sidoo kale waa inuu noqdaa
		// YYYY-MM-DD.
		//
		// =============================================

		toDate, err := time.Parse(
			"2006-01-02",
			req.To,
		)

		// ---------------------------------------------
		// Haddii To date aanu sax ahayn,
		// error ayaa la soo celinayaa.
		// ---------------------------------------------

		if err != nil {
			return nil, errors.New(
				"invalid to date",
			)
		}

		// =============================================
		// CHECK DATE ORDER
		// =============================================
		//
		// From date kama dambeyn karto To date.
		//
		// Tusaale sax ah:
		//
		// From = 2026-01-01
		// To   = 2026-01-31
		//
		// ✅
		//
		// Tusaale khaldan:
		//
		// From = 2026-02-01
		// To   = 2026-01-01
		//
		// ❌
		//
		// fromDate.After(toDate)
		// wuxuu hubinayaa haddii From uu ka dambeeyo To.
		//
		// =============================================

		if fromDate.After(toDate) {
			return nil, errors.New(
				"from date cannot be greater than to date",
			)
		}

	// =================================================
	// INVALID PERIOD
	// =================================================
	//
	// Haddii user-ku soo diro period aan ka mid ahayn:
	//
	// daily
	// weekly
	// monthly
	// yearly
	// all
	// range
	//
	// error ayaa la soo celinayaa.
	//

	default:
		return nil, errors.New(
			"invalid report period",
		)
	}

	// =================================================
	// REPOSITORY
	// =================================================
	//
	// Haddii validation-ka oo dhan sax yahay,
	// request-ka waxaa loo gudbinayaa Repository.
	//
	// Repository ayaa database-ka ka soo qaadaya
	// xogta report-ka.
	//
	// =================================================

	report, err := s.repository.GetReport(req)

	// -------------------------------------------------
	// Haddii Repository/database error bixiyo,
	// error-ka waa la soo celinayaa.
	// -------------------------------------------------

	if err != nil {
		return nil, err
	}

	// =================================================
	// BALANCE
	// =================================================
	//
	// Balance waxaa lagu xisaabinayaa:
	//
	// Total Payments - Paid
	//
	// Tusaale:
	//
	// TotalPayments = $1000
	// Paid          = $700
	//
	// Balance       = $300
	//
	// =================================================

	report.Balance =
		report.TotalPayments - report.Paid

	// =================================================
	// RETURN REPORT
	// =================================================
	//
	// Report-ka la xisaabiyay ayaa loo celinayaa
	// Handler-ka.
	//
	// Handler-ka ayaa markaas HTTP JSON response
	// u diraaya client-ka.
	//
	// =================================================

	return report, nil
}

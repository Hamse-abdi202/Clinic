package handlers

import (
	"net/http"

	"clinic-system/models"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// REPORT HANDLER
// ReportHandler waa Handler-ka qaybta Reports.
// Shaqadiisu waa inuu qaabilo HTTP request-ka
// marka user-ku rabo inuu helo report.
// Handler-ku wuxuu sameynayaa 3 waxyaalood oo waaweyn:
// 1. Query parameters ayuu akhriyaa
// 2. Service ayuu wacaa
// 3. JSON response ayuu Client-ka u diraa
// Handler-ku MA qabanayo:
// ❌ SQL
// ❌ Database operations
// ❌ PostgreSQL queries
// ❌ Business logic
// Flow-ka guud:
// Frontend / Postman
//        ↓
// ReportHandler
//        ↓
// ReportService
//        ↓
// ReportRepository
//        ↓
// PostgreSQL

type ReportHandler struct {

	// service wuxuu hayaa ReportService.
	//
	// Handler-ku Service-kan ayuu u isticmaalaa
	// inuu helo report-ka la codsaday.
	service services.ReportService
}

// NewReportHandler wuxuu abuuraa ReportHandler cusub.
//
// Service-ka waxaa constructor-ka lagu siinayaa,
// si Handler-ku ugu xirnaado ReportService.
//
// Tusaale:
//
// reportHandler := NewReportHandler(reportService)

func NewReportHandler(
	service services.ReportService,
) *ReportHandler {

	return &ReportHandler{
		service: service,
	}
}

// GET REPORT
// Endpoint:
// GET /reports?period=daily
// GET /reports?period=weekly
// GET /reports?period=monthly
// GET /reports?period=yearly
// GET /reports?period=range&from=2026z
//
// Handler-kan wuxuu qaabilayaa request-ka report-ka.
//
// Tusaale:
//
// GET /reports?period=daily
//
// ama:
//
// GET /reports?period=monthly
//
// ama:
//
// GET /reports?period=range&from=2026-01-01&to=2026-01-31

func (h *ReportHandler) GetReport(c *gin.Context) {

	req := models.ReportRequest{
		Period: c.DefaultQuery("period", "daily"),
		From:   c.Query("from"),
		To:     c.Query("to"),
	}

	// SERVICE

	// Markii query parameters la akhriyay,
	// request-ka waxaa loo diraa ReportService.

	report, err := h.service.GetReport(req)

	if err != nil {

		// 400 = Bad Request.
		//
		// Waxaa loo isticmaalaa marka request-ka
		// uusan sax ahayn ama Service-ku uu soo celiyo
		// error la xiriira request-ka.
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,

				// err.Error() wuxuu soo celinayaa
				// fariinta error-ka.
				"message": err.Error(),
			},
		)

		// Function-ka halkan ayaa lagu joojinayaa.
		return
	}

	// RESPONSE
	// Haddii report-ka si successful ah loo helo,
	// waxaa Client-ka loo celinayaa:
	// 200 OK
	// report-ka waxaa lagu gelinayaa "data".
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,

			// Fariinta success-ka.
			"message": "Report loaded successfully",

			// Xogta report-ka.
			"data": report,
		},
	)
}

package handlers

import (
	"net/http"

	"clinic-system/models"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// PRESCRIPTION HANDLER
// PrescriptionHandler waa Handler-ka qaybta Prescription.
//
// Handler-ku wuxuu qaabilaa HTTP requests-ka Client-ka,
// kadibna wuxuu request-ka u diraa PrescriptionService.
//
// Handler-ku MA qabto:
//
// ❌ SQL
// ❌ Database
// ❌ PostgreSQL
// ❌ Repository logic
//
// Shaqada Handler-ka waa:
//
// 1. Qaadashada HTTP request
// 2. JSON binding
// 3. Basic validation haddii loo baahdo
// 4. Wicitaanka Service-ka
// 5. Soo celinta JSON response
//
// Flow-ka guud:
//
// Frontend / Postman
//        ↓
// Prescription Handler
//        ↓
// Prescription Service
//        ↓
// Prescription Repository
//        ↓
// PostgreSQL

type PrescriptionHandler struct {

	// service wuxuu hayaa PrescriptionService.
	//
	// Handler-ku Service-kan ayuu u isticmaalaa
	// inuu fuliyo Prescription operations-ka.
	service services.PrescriptionService
}

// NewPrescriptionHandler wuxuu abuuraa
// PrescriptionHandler cusub.
//
// Service-ka waxaa constructor-ka lagu siinayaa,
// si Handler-ku ugu xirnaado Service layer-ka.
//
// Tusaale:
//
// prescriptionHandler := NewPrescriptionHandler(
//     prescriptionService,
// )

func NewPrescriptionHandler(
	service services.PrescriptionService,
) *PrescriptionHandler {

	return &PrescriptionHandler{
		service: service,
	}
}

// Endpoint-kan waxaa loo isticmaalaa in lagu abuuro
// Prescription cusub.

// Flow:
//
// Client
//   ↓
// CreatePrescription()
//   ↓
// ShouldBindJSON()
//   ↓
// PrescriptionService
//   ↓
// PrescriptionRepository
//   ↓
// PostgreSQL

func (h *PrescriptionHandler) CreatePrescription(
	c *gin.Context,
) {

	// REQUEST STRUCT
	// req wuxuu kaydinayaa JSON-ka Client-ku
	// soo diray.
	// PrescriptionRequest waa model-ka loogu talagalay
	// request-ka abuurista Prescription.
	var req models.PrescriptionRequest
	// BIND JSON
	// ShouldBindJSON wuxuu JSON body-ga request-ka
	// u beddelayaa Go struct-ka req.
	//
	// Haddii JSON-ku khaldan yahay, error ayaa dhacaya.
	if err := c.ShouldBindJSON(&req); err != nil {

		// 400 = Bad Request.
		//
		// Waxaa loo isticmaalaa marka Client-ku
		// soo diro request aan sax ahayn.
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "invalid request body",

				// err.Error() wuxuu Client-ka siinayaa
				// faahfaahinta error-ka.
				"error": err.Error(),
			},
		)

		// Halkan function-ka ayaa lagu joojinayaa.
		return
	}

	// SERVICE
	// Marka JSON-ku sax noqdo,
	// request-ka waxaa loo diraa Service-ka.
	//
	// Handler-ku database si toos ah uguma xirna.
	//
	// Service-ka ayaa qaabilsan business logic-ka.
	//
	// result:
	// Waa xogta Prescription-ka la abuuray.
	//
	// err:
	// Waa error haddii operation-ku fashilmo.
	result, err :=
		h.service.CreatePrescription(req)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		// 400 = Bad Request.
		//
		// Error-ka Service-ka ayaa Client-ka loo celinayaa.
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	// SUCCESS
	// 201 = Created.
	// Waxaa loo isticmaalaa marka resource cusub
	// si successful ah loo abuuro.
	c.JSON(
		http.StatusCreated,
		gin.H{
			"success": true,

			// Fariinta successful operation-ka.
			"message": "prescriptions created successfully",

			// result = Prescription-ka cusub.
			"data": result,
		},
	)
}

// GET PRESCRIPTIONS
// GET /prescriptions
//
// Endpoint-kan wuxuu soo celinayaa dhammaan
// Prescriptions-ka system-ka ku jira.
//
// Flow:
//
// GET /prescriptions
//        ↓
// GetPrescriptions()
//        ↓
// PrescriptionService
//        ↓
// PrescriptionRepository
//        ↓
// PostgreSQL

func (h *PrescriptionHandler) GetPrescriptions(
	c *gin.Context,
) {

	// Service-ka ayaa laga codsanayaa dhammaan
	// Prescriptions-ka.
	//
	// prescriptions:
	// List-ka Prescriptions-ka.
	//
	// err:
	// Error haddii operation-ku fashilmo.
	prescriptions, err :=
		h.service.GetPrescriptions()

	// Haddii error dhaco.
	if err != nil {

		// 500 = Internal Server Error.
		//
		// Waxaa loo isticmaalaa marka server-ka
		// gudaha uu la kulmo dhibaato.
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"success": false,
				"message": "failed to fetch prescriptions",
				"error":   err.Error(),
			},
		)

		return
	}
	// SUCCESS
	// Haddii Prescriptions-ka si successful ah loo helo:
	// 200 = OK.
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "prescriptions fetched successfully",

			// prescriptions = dhammaan prescriptions-ka.
			"data": prescriptions,
		},
	)
}

// DISPENSE PRESCRIPTIONS
// POST /prescriptions/dispense
//
// Endpoint-kan waxaa loo isticmaalaa in Prescription-ka
// lagu sameeyo dispense, taas oo macnaheedu yahay in
// daawooyinka ku jira Prescription-ka loo diyaariyo/bixiyo
// bukaanka.
//
// Flow:
//
// Client
//   ↓
// DispensePrescription()
//   ↓
// ShouldBindJSON()
//   ↓
// PrescriptionService
//   ↓
// PrescriptionRepository
//   ↓
// PostgreSQL

func (h *PrescriptionHandler) DispensePrescription(
	c *gin.Context,
) {
	// REQUEST STRUCT
	// req wuxuu kaydinayaa xogta JSON-ka
	// ee dispense request-ka.
	// DispensePrescriptionsRequest waa model-ka
	// loogu talagalay dispense operation-ka.
	var req models.DispensePrescriptionsRequest
	// JSON body-ga Client-ka waxaa loo beddelayaa
	// Go struct-ka req.
	if err := c.ShouldBindJSON(&req); err != nil {

		// 400 = Bad Request.
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "invalid request body",
				"error":   err.Error(),
			},
		)

		return
	}
	// SERVICE
	// Request-ka waxaa loo diraa PrescriptionService.
	// Service-ka ayaa fulinaya business logic-ka
	// la xiriira dispense-ka.
	// result:
	// Xogta ka dhalatay dispense operation-ka.
	result, err :=
		h.service.DispensePrescriptions(req)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		// 400 = Bad Request.
		//
		// Error-ka Service-ka ayaa Client-ka loo celinayaa.
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	// SUCCESS
	// 200 = OK.
	//
	// Dispense operation-ku successful ayuu noqday.
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,

			// Fariinta successful operation-ka.
			"message": "medicines dispensed successfully",

			// result = xogta dispense-ka.
			"data": result,
		},
	)
}

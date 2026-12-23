package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// =====================================================
// PHARMACY HANDLER
// =====================================================
//
// PharmacyHandler waa Handler-ka qaybta Pharmacy.
//
// Handler-ku wuxuu qaabilaa HTTP request-ka Client-ka,
// kadibna wuxuu request-ka u diraa PharmacyService.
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
// 1. Qaadashada request-ka
// 2. JSON binding
// 3. Basic validation
// 4. Service calling
// 5. HTTP response
//
// Flow:
//
// Frontend / Postman
//        ↓
// Pharmacy Handler
//        ↓
// Pharmacy Service
//        ↓
// Pharmacy Repository
//        ↓
// PostgreSQL
//
// =====================================================

type PharmacyHandler struct {

	// service wuxuu hayaa PharmacyService.
	//
	// Handler-ku wuxuu Service-kan u isticmaalaa
	// inuu fuliyo Pharmacy operations-ka.
	service services.PharmacyService
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewPharmacyHandler wuxuu abuuraa PharmacyHandler cusub.
//
// Service-ka ayaa constructor-ka lagu siinayaa,
// si Handler-ku ugu xirnaado Service layer-ka.
//
// Tusaale:
//
// pharmacyHandler := NewPharmacyHandler(
//     pharmacyService,
// )
//
// =====================================================

func NewPharmacyHandler(
	service services.PharmacyService,
) *PharmacyHandler {

	return &PharmacyHandler{
		service: service,
	}
}

// =====================================================
// DISPENSE MEDICINE
// POST /pharmacy/dispense
// =====================================================
//
// Endpoint-kan waxaa loo isticmaalaa in Pharmacy-ga
// uu bukaanka ugu bixiyo Medicine ku jira Prescription.
//
// Tusaale Request:
//
// POST /pharmacy/dispense
//
// {
//     "prescription_id": 5,
//     "dispensed_by": "pharmacist"
// }
//
// Flow:
//
// Client
//   ↓
// DispenseMedicine()
//   ↓
// JSON Binding
//   ↓
// Validation
//   ↓
// PharmacyService
//   ↓
// PharmacyRepository
//   ↓
// Database
//
// =====================================================

func (h *PharmacyHandler) DispenseMedicine(
	c *gin.Context,
) {

	// =================================================
	// DEBUG LOG
	// =================================================
	//
	// log.Println wuxuu terminal-ka ku daabacayaa
	// message-kan.
	//
	// Waxaa loo isticmaalaa debugging si aad u aragto
	// halka uu request-ku marayo.
	log.Println("========== PHARMACY DISPENSE ==========")

	// =================================================
	// REQUEST STRUCT
	// =================================================
	//
	// req waa struct yar oo loogu talagalay JSON-ka
	// Client-ku soo dirayo.
	//
	// PrescriptionID:
	// ID-ga Prescription-ka.
	//
	// DispensedBy:
	// Qofka Medicine-ka bixiyay.
	var req struct {
		PrescriptionID int    `json:"prescription_id"`
		DispensedBy    string `json:"dispensed_by"`
	}

	// =================================================
	// READ JSON
	// =================================================
	//
	// ShouldBindJSON wuxuu JSON body-ga request-ka
	// u beddelayaa Go struct-ka req.
	//
	// Haddii JSON-ku khaldan yahay, error ayaa dhacaya.
	if err := c.ShouldBindJSON(&req); err != nil {

		// Error-ka waxaa lagu daabacayaa terminal-ka.
		log.Println("❌ STEP 1 - JSON ERROR:", err.Error())

		// 400 Bad Request
		//
		// Waxaa loo isticmaalaa marka request-ka
		// Client-ku soo diray aanu sax ahayn.
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Haddii JSON-ku sax yahay, xogta request-ka
	// waxaa lagu daabacayaa terminal-ka.
	log.Println(
		"✅ STEP 1 - JSON OK",
		"prescription_id =", req.PrescriptionID,
		"dispensed_by =", req.DispensedBy,
	)

	// =================================================
	// VALIDATE ID
	// =================================================
	//
	// Prescription ID waa inuu ka weyn yahay 0.
	//
	// 0  ❌
	// -1 ❌
	// 5  ✅
	if req.PrescriptionID <= 0 {

		log.Println(
			"❌ STEP 2 - INVALID PRESCRIPTION ID:",
			req.PrescriptionID,
		)

		// 400 = Bad Request.
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "prescription number is required",

			// received wuxuu Client-ka tusayaa
			// value-ga uu soo diray.
			"received": req.PrescriptionID,
		})

		return
	}

	// =================================================
	// DISPENSED BY
	// =================================================
	//
	// strings.TrimSpace wuxuu ka saarayaa spaces-ka
	// bilowga iyo dhammaadka text-ka.
	//
	// Tusaale:
	//
	// "  pharmacist  "
	//
	// wuxuu noqonayaa:
	//
	// "pharmacist"
	dispensedBy := strings.TrimSpace(req.DispensedBy)

	// Haddii Client-ku uusan soo dirin dispensed_by,
	// default ahaan waxaan isticmaaleynaa "pharmacist".
	if dispensedBy == "" {
		dispensedBy = "pharmacist"
	}

	// Validation-ku waa successful.
	log.Println(
		"✅ STEP 2 - Validation OK",
	)

	// =================================================
	// SERVICE
	// =================================================
	//
	// Hadda request-ku validation-ka wuu ka gudbay.
	//
	// Handler-ku wuxuu wacayaa PharmacyService.
	log.Println(
		"➡️ STEP 3 - Calling service...",
	)

	// Service-ka waxaa loo dirayaa:
	//
	// 1. PrescriptionID
	// 2. Qofka Medicine-ka bixiyay
	//
	// result wuxuu soo celinayaa xogta dispense-ka.
	//
	// err wuxuu soo celinayaa error haddii operation-ku
	// fashilmo.
	result, err := h.service.DispenseMedicine(
		req.PrescriptionID,
		dispensedBy,
	)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		// Error-ka terminal-ka ayaa lagu daabacayaa.
		log.Println(
			"❌ STEP 3 - SERVICE ERROR:",
			err.Error(),
		)

		// Error message-ka waxaa lagu kaydinayaa variable.
		message := err.Error()

		// Default status code waa 400.
		//
		// Haddii error-ku yahay validation/business error,
		// 400 ayaa la isticmaali karaa.
		statusCode := http.StatusBadRequest

		// Error message-ka lowercase ayaa loo beddelayaa.
		//
		// Tani waxay fududaynaysaa strings.Contains.
		lower := strings.ToLower(message)

		// Haddii error-ku ku jiro "not found",
		// resource-ka lama helin.
		//
		// Status = 404
		if strings.Contains(lower, "not found") {
			statusCode = http.StatusNotFound
		}

		// Haddii error-ku ku jiro "failed",
		// waxaa loo tixgelinayaa server/internal error.
		//
		// Status = 500
		if strings.Contains(lower, "failed") {
			statusCode = http.StatusInternalServerError
		}

		// Error response-ka Client-ka ayaa loo celinayaa.
		c.JSON(statusCode, gin.H{
			"success": false,
			"message": message,
		})

		return
	}

	// =================================================
	// SUCCESS
	// =================================================
	//
	// Haddii error uusan jirin, Medicine-ka waa la
	// dispense-gareeyay.
	log.Println(
		"✅ STEP 4 - DISPENSE SUCCESS",
	)

	// 200 = OK
	//
	// Operation-ku waa successful.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "medicine dispensed successfully",

		// data wuxuu Client-ka siinayaa xogta
		// dispense-ka.
		"data": gin.H{

			// Prescription ID-ga.
			"prescription_id": result["prescription_id"],

			// Medication ID-ga.
			"medication_id": result["medication_id"],

			// Magaca Medication-ka.
			"medication": result["medication"],

			// Tirada Medicine-ka la bixiyay.
			"quantity": result["quantity"],

			// Qiimaha hal unit.
			"unit_price": result["unit_price"],

			// Qiimaha guud.
			"total_price": result["total_price"],

			// Qofka Medicine-ka bixiyay.
			"dispensed_by": result["dispensed_by"],

			// Status-ka dispense-ka.
			"status": result["status"],
		},
	})
}

// =====================================================
// GET ALL DISPENSES
// GET /pharmacy/dispenses
// =====================================================
//
// Endpoint-kan wuxuu soo celinayaa dhammaan
// Medicine dispense records-ka.
//
// Flow:
//
// GET /pharmacy/dispenses
//          ↓
// GetDispenses()
//          ↓
// PharmacyService
//          ↓
// Repository
//          ↓
// Database
//
// =====================================================

func (h *PharmacyHandler) GetDispenses(
	c *gin.Context,
) {

	// Service-ka ayaa laga codsanayaa dhammaan
	// Pharmacy dispense records-ka.
	//
	// dispenses = list-ka records-ka
	// err       = error haddii operation-ku fashilmo
	dispenses, err := h.service.GetDispenses()

	// Haddii error dhaco.
	if err != nil {

		// 500 = Internal Server Error.
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"success": false,
				"message": "failed to load pharmacy dispenses",
				"error":   err.Error(),
			},
		)

		return
	}

	// Haddii xogta si successful ah loo helo.
	//
	// 200 = OK.
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "pharmacy dispenses loaded successfully",

			// Dhammaan dispense records-ka.
			"data": dispenses,
		},
	)
}

// =====================================================
// GET DISPENSE BY ID
// GET /pharmacy/dispenses/:id
// =====================================================
//
// Endpoint-kan wuxuu soo celinayaa dispense record
// gaar ah.
//
// Tusaale:
//
// GET /pharmacy/dispenses/10
//
// :id = 10
//
// =====================================================

func (h *PharmacyHandler) GetDispenseByID(
	c *gin.Context,
) {

	// =================================================
	// READ ID
	// =================================================
	//
	// c.Param("id") wuxuu URL-ka ka soo qaadanayaa
	// value-ga :id.
	//
	// strings.TrimSpace wuxuu ka saaraya spaces-ka.
	idParam := strings.TrimSpace(
		c.Param("id"),
	)

	// =================================================
	// CONVERT ID
	// =================================================
	//
	// URL parameter-ku waa string.
	//
	// strconv.Atoi wuxuu string-ka u beddelayaa int.
	//
	// Tusaale:
	//
	// "10" → 10
	//
	id, err := strconv.Atoi(idParam)

	// Hubi in ID-gu yahay number sax ah
	// oo ka weyn 0.
	if err != nil || id <= 0 {

		// 400 = Bad Request.
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "invalid dispense id",
			},
		)

		return
	}

	// =================================================
	// SERVICE
	// =================================================
	//
	// ID-ga waxaa loo diraa PharmacyService.
	//
	// Service-ku wuxuu raadinayaa dispense record-ka
	// leh ID-gaas.
	dispense, err := h.service.GetDispenseByID(id)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		// Default ahaan waxaan isticmaaleynaa
		// 500 Internal Server Error.
		statusCode := http.StatusInternalServerError

		// Error message-ka lowercase ayaa loo beddelayaa.
		//
		// Haddii error-ku leeyahay "not found",
		// waxaan u beddelaynaa 404.
		if strings.Contains(
			strings.ToLower(err.Error()),
			"not found",
		) {
			statusCode = http.StatusNotFound
		}

		// Response-ka error-ka.
		c.JSON(
			statusCode,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	// =================================================
	// SUCCESS
	// =================================================
	//
	// Haddii dispense-ka la helo:
	//
	// 200 = OK.
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "dispense loaded successfully",

			// Xogta dispense-ka.
			"data": dispense,
		},
	)
}

package handlers

import (
	"net/http"
	"strings"

	"clinic-system/models"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// =====================================================
// MEDICATION HANDLER
// =====================================================
//
// MedicationHandler waa Handler-ka qaybta Medication.
//
// Handler-ku wuxuu qaabilaa HTTP requests-ka ka imanaya
// Frontend, Postman, ama Client kale.
//
// Handler-ku wuxuu qabtaa:
//
// 1. Qaadashada HTTP request
// 2. JSON binding
// 3. Basic validation
// 4. Input cleaning
// 5. Wicitaanka Service-ka
// 6. Soo celinta JSON response
//
// Handler-ku MA qabto:
//
// ❌ SQL
// ❌ Database
// ❌ config.DB
// ❌ PostgreSQL
// ❌ Business logic culus
//
// Database-ka waxaa maamula Repository.
//
// Flow-ka project-ka:
//
// Frontend
//    ↓
// Router
//    ↓
// Medication Handler
//    ↓
// Medication Service
//    ↓
// Medication Repository
//    ↓
// PostgreSQL
//
// =====================================================

type MedicationHandler struct {

	// service wuxuu hayaa MedicationService.
	//
	// Handler-ku Service-kan ayuu u isticmaalaa inuu
	// fuliyo shaqada Medication.
	//
	// Tusaale:
	//
	// h.service.AddMedication(...)
	//
	// h.service.GetMedications()
	//
	service services.MedicationService
}

// =====================================================
// CONSTRUCTOR
// =====================================================
//
// NewMedicationHandler wuxuu abuuraa MedicationHandler.
// Waxaa loo baahan yahay MedicationService si Handler-ku
// u awoodo inuu Service-ka la xiriiro.
//
// Tusaale:
//
// medicationService := services.NewMedicationService(...)
//
// medicationHandler := NewMedicationHandler(
//     medicationService,
// )
//
// =====================================================

func NewMedicationHandler(
	service services.MedicationService,
) *MedicationHandler {

	return &MedicationHandler{
		service: service,
	}
}

// =====================================================
// ADD MEDICATION
// POST /medications
// =====================================================
//
// Endpoint-kan waxaa loo isticmaalaa in lagu daro
// Medication cusub.
//
// Tusaale request:
//
// POST /medications
//
// {
//     "name": "Paracetamol",
//     "category": "Painkiller",
//     "dosage": "500mg",
//     "stock": 100,
//     "price": 5
// }
//
// Flow:
//
// Client
//   ↓
// AddMedication()
//   ↓
// JSON Binding
//   ↓
// Input Cleaning
//   ↓
// Validation
//   ↓
// Medication Service
//   ↓
// Repository
//   ↓
// Database
//
// =====================================================

func (h *MedicationHandler) AddMedication(
	c *gin.Context,
) {

	// req waa variable lagu kaydinayo JSON-ka
	// Client-ku soo diray.
	//
	// CreateMedicationRequest waa request model-ka
	// loogu talagalay abuurista Medication cusub.
	var req models.CreateMedicationRequest

	// =================================================
	// JSON BODY
	// =================================================
	//
	// ShouldBindJSON wuxuu JSON body-ga request-ka
	// u beddelayaa Go struct-ka req.
	//
	// Haddii JSON-ku khaldan yahay, error ayaa dhacaya.
	if err := c.ShouldBindJSON(&req); err != nil {

		// 400 Bad Request
		//
		// Waxaa loo isticmaalaa marka Client-ku
		// soo diro request aan sax ahayn.
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",

			// err.Error() wuxuu soo celinayaa faahfaahinta
			// error-ka dhacay.
			"error": err.Error(),
		})

		// return wuxuu joojinayaa function-ka.
		return
	}

	// =================================================
	// CLEAN INPUT
	// =================================================
	//
	// strings.TrimSpace wuxuu ka saarayaa spaces-ka
	// bilowga iyo dhammaadka text-ka.
	//
	// Tusaale:
	//
	// "  Paracetamol  "
	//
	// wuxuu noqonayaa:
	//
	// "Paracetamol"
	//
	req.Name = strings.TrimSpace(req.Name)
	req.Category = strings.TrimSpace(req.Category)
	req.Dosage = strings.TrimSpace(req.Dosage)

	// =================================================
	// BASIC VALIDATION
	// =================================================

	// Hubi in magaca Medication-ka la soo diray.
	//
	// Haddii Name uu empty yahay, request-ku waa invalid.
	if req.Name == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "medication name is required",
		})

		return
	}

	// Hubi in Category la soo diray.
	if req.Category == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "category is required",
		})

		return
	}

	// Hubi in Dosage la soo diray.
	if req.Dosage == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "dosage is required",
		})

		return
	}

	// Stock ma noqon karo number negative ah.
	//
	// Tusaale:
	//
	// stock = -10 ❌
	// stock = 10  ✅
	if req.Stock < 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "stock cannot be negative",
		})

		return
	}

	// Price-na ma noqon karo negative.
	//
	// price = -5 ❌
	// price = 5  ✅
	if req.Price < 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "price cannot be negative",
		})

		return
	}

	// =================================================
	// CALL SERVICE
	// =================================================
	//
	// Marka request-ku validation-ka ka gudbo,
	// Handler-ku wuxuu xogta u diraa Service-ka.
	//
	// Handler-ku database si toos ah uguma xirna.
	//
	// &req:
	// Address-ka request-ka ayaa Service-ka loo dirayaa.
	//
	// medication:
	// Medication-ka cusub ee la abuuray.
	//
	// err:
	// Error haddii wax dhibaato ah dhacdo.
	medication, err := h.service.AddMedication(&req)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		// 500 Internal Server Error
		//
		// Waxaa loo isticmaalaa marka server/service/database
		// uu la kulmo dhibaato.
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "failed to add medication",
			"error":   err.Error(),
		})

		return
	}

	// =================================================
	// SUCCESS RESPONSE
	// =================================================
	//
	// 201 Created = resource cusub ayaa la abuuray.
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Medication added successfully",

		// Medication-ka cusub ayaa response-ka lagu
		// soo celinayaa.
		"data": medication,
	})
}

// =====================================================
// GET MEDICATIONS
// GET /medications
// =====================================================
//
// Endpoint-kan wuxuu soo celinayaa dhammaan
// Medications-ka ku jira system-ka.
//
// Flow:
//
// GET /medications
//       ↓
// GetMedications()
//       ↓
// Medication Service
//       ↓
// Repository
//       ↓
// Database
//
// =====================================================

func (h *MedicationHandler) GetMedications(
	c *gin.Context,
) {

	// Service-ka ayaa laga codsanayaa dhammaan
	// Medications-ka.
	medications, err := h.service.GetMedications()

	// Haddii error dhaco.
	if err != nil {

		// 500 = Internal Server Error.
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "failed to load medications",
			"error":   err.Error(),
		})

		return
	}

	// Haddii xogta si successful ah loo helo.
	//
	// http.StatusOK = 200
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Medications loaded successfully",

		// medications = list-ka Medications-ka.
		"data": medications,
	})
}

// =====================================================
// SEARCH MEDICATIONS
// GET /medications/search?q=para
// =====================================================
//
// Endpoint-kan waxaa loo isticmaalaa search.
//
// Tusaale:
//
// GET /medications/search?q=para
//
// "q" waa query parameter.
//
// q = para
//
// Flow:
//
// Request
//   ↓
// c.Query("q")
//   ↓
// TrimSpace
//   ↓
// Validation
//   ↓
// Service
//   ↓
// Repository
//   ↓
// Database
//
// =====================================================

func (h *MedicationHandler) SearchMedications(
	c *gin.Context,
) {

	// c.Query("q") wuxuu URL-ka ka soo qaadanayaa
	// query parameter-ka la yiraahdo "q".
	//
	// Tusaale:
	//
	// /medications/search?q=para
	//
	// c.Query("q") = "para"
	//
	// TrimSpace wuxuu ka saaraya spaces-ka.
	query := strings.TrimSpace(
		c.Query("q"),
	)

	// Hubi in user-ku soo diray search query.
	if query == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "query parameter 'q' is required",
		})

		return
	}

	// Search query-ga waxaa loo diraa Service-ka.
	//
	// Service-ka ayaa sii wadi doona search-ka
	// ilaa Repository/Database.
	medications, err := h.service.SearchMedications(
		query,
	)

	// Haddii search-ku error dhaco.
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "failed to search medications",
			"error":   err.Error(),
		})

		return
	}

	// Search successful.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Medications search completed",
		"data":    medications,
	})
}

// =====================================================
// GET MEDICATION BY ID
// GET /medications/:id
// =====================================================
//
// Endpoint-kan wuxuu soo celinayaa Medication
// gaar ah iyadoo la isticmaalayo ID.
//
// Tusaale:
//
// GET /medications/10
//
// :id = 10
//
// =====================================================

func (h *MedicationHandler) GetMedicationByID(
	c *gin.Context,
) {

	// c.Param("id") wuxuu URL-ka ka soo qaadanayaa
	// value-ga :id.
	//
	// Tusaale:
	//
	// /medications/10
	//
	// id = "10"
	//
	// Halkan id weli waa string.
	id := c.Param("id")

	// ID-ga Service-ka ayaa loo diraa.
	//
	// Service-ka ayaa raadinaya Medication-ka
	// leh ID-gaas.
	medication, err := h.service.GetMedicationByID(id)

	// Haddii Medication-ka la waayo ama Service-ku
	// error soo celiyo.
	if err != nil {

		// 404 Not Found
		//
		// Waxaa loo isticmaalaa marka resource-ka
		// la raadinayo aan la helin.
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "medication not found",
			"error":   err.Error(),
		})

		return
	}

	// Medication-ka waa la helay.
	//
	// 200 = OK.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Medication loaded successfully",
		"data":    medication,
	})
}

// =====================================================
// UPDATE MEDICATION
// PUT /medications/:id
// =====================================================
//
// Endpoint-kan waxaa loo isticmaalaa in lagu
// update-gareeyo Medication hore u jiray.
//
// Tusaale:
//
// PUT /medications/10
//
// URL:
// :id = 10
//
// Body:
//
// {
//     "name": "Paracetamol",
//     "category": "Painkiller",
//     "dosage": "500mg",
//     "stock": 200,
//     "price": 6
// }
//
// =====================================================

func (h *MedicationHandler) UpdateMedication(
	c *gin.Context,
) {

	// URL-ka waxaa laga soo qaadanayaa Medication ID.
	id := c.Param("id")

	// req wuxuu kaydinayaa xogta cusub ee
	// Medication-ka lagu update-gareynayo.
	var req models.UpdateMedicationRequest

	// =================================================
	// READ JSON BODY
	// =================================================
	//
	// JSON body-ga waxaa loo beddelayaa req.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// =================================================
	// CLEAN INPUT
	// =================================================
	//
	// Spaces-ka aan loo baahnayn ayaa laga saaraya
	// fields-ka text-ka ah.
	req.Name = strings.TrimSpace(req.Name)
	req.Category = strings.TrimSpace(req.Category)
	req.Dosage = strings.TrimSpace(req.Dosage)

	// =================================================
	// VALIDATION
	// =================================================

	// Medication name waa inuu jiro.
	if req.Name == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "medication name is required",
		})

		return
	}

	// Stock ma noqon karo negative.
	if req.Stock < 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "stock cannot be negative",
		})

		return
	}

	// Price ma noqon karo negative.
	if req.Price < 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "price cannot be negative",
		})

		return
	}

	// CALL SERVICE
	// Waxaa Service-ka loo dirayaa:
	// 1. id  → Medication-ka la update-gareynayo
	// 2. &req → xogta cusub
	medication, err := h.service.UpdateMedication(
		id,
		&req,
	)

	// Haddii update-ku fashilmo.
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "failed to update medication",
			"error":   err.Error(),
		})

		return
	}

	// Update successful.
	//
	// 200 = OK.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Medication updated successfully",
		"data":    medication,
	})
}

// DELETE MEDICATION
// Endpoint-kan waxaa loo isticmaalaa in lagu
// tirtiro Medication.
// Tusaale:
// Flow:
// DELETE request
//
//	↓
//
// DeleteMedication()
//
//	↓
//
// Medication Service
//
//	↓
//
// Repository
//
//	↓
//
// Database
func (h *MedicationHandler) DeleteMedication(
	c *gin.Context,
) {

	// URL-ka waxaa laga soo qaadanayaa Medication ID.
	//
	// Tusaale:
	//
	// /medications/10
	//
	// id = "10"
	id := c.Param("id")

	// ID-ga waxaa loo diraa Service-ka.
	//
	// Service-ka ayaa mas'uul ka ah delete operation-ka.
	err := h.service.DeleteMedication(id)

	// Haddii delete-ku error dhaco.
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "failed to delete medication",
			"error":   err.Error(),
		})

		return
	}

	// SUCCESS RESPONSE
	// 200 = OK.
	// Medication-ka si successful ah ayaa loo delete-gareeyay.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Medication deleted successfully",
	})
}

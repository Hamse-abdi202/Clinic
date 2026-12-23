package handlers

import (
	"net/http"
	"strconv"

	"clinic-system/models"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// DOCTOR HANDLER
// DoctorHandler waa qaybta Handler-ka ee Doctor.
// Handler-ku wuxuu qaabilaa HTTP Request-ka ka imanaya
// Client-ka (Frontend / Postman), kadibna wuxuu request-ka
// u diraa Service-ka.
// Handler-ku database si toos ah uguma shaqeeyo.
// Flow-ka guud:
// Client
//   ↓
// Router
//   ↓
// DoctorHandler
//   ↓
// DoctorService
//   ↓
// DoctorRepository
//   ↓
// PostgreSQL
//

type DoctorHandler struct {

	// service wuxuu hayaa DoctorService.
	//
	// Handler-ku wuxuu Service-ka u isticmaalaa inuu
	// fuliyo business logic-ka Doctor.
	//
	// Tusaale:
	// h.service.CreateDoctor(req)
	//
	service *services.DoctorService
}

// NewDoctorHandler wuxuu abuuraa DoctorHandler cusub.
// Waxaa loo baahan yahay service si Handler-ku u awoodo
// inuu la xiriiro DoctorService.
// Tusaale:
// doctorService := services.NewDoctorService(...)
// doctorHandler := handlers.NewDoctorHandler(doctorService)

func NewDoctorHandler(
	service *services.DoctorService,
) *DoctorHandler {

	return &DoctorHandler{
		service: service,
	}
}

// CREATE DOCTOR
// POST /doctors
// Endpoint-kan waxaa loo isticmaalaa in lagu abuuro
// Doctor cusub.
// Flow:
// POST /doctors
//      ↓
// CreateDoctor()
//      ↓
// ShouldBindJSON()
//      ↓
// DoctorService.CreateDoctor()
//      ↓
// Repository
//      ↓
// Database

func (h *DoctorHandler) CreateDoctor(c *gin.Context) {

	// req waa variable lagu kaydinayo xogta Doctor-ka
	// ee Client-ku soo diray.
	//
	// models.CreateDoctorRequest waa request model-ka
	// loogu talagalay abuurista Doctor cusub.
	var req models.CreateDoctorRequest

	// READ JSON BODY
	// ShouldBindJSON wuxuu JSON-ka Client-ku soo diray
	// u beddelayaa Go struct-ka req.
	// Tusaale JSON:
	// {
	//   "name": "Ahmed",
	//   "email": "ahmed@example.com"
	// }
	//
	// Haddii JSON-ku khaldan yahay, error ayaa imanaya.
	//
	if err := c.ShouldBindJSON(&req); err != nil {

		// 400 Bad Request
		//
		// Waxaa la isticmaalayaa marka Client-ku soo diro
		// request aan sax ahayn.
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "invalid request body",
			},
		)

		// return wuxuu joojinayaa function-ka.
		//
		// Haddii aan return la isticmaalin, code-ku wuxuu
		// sii wadi lahaa Service-ka.
		return
	}

	// =================================================
	// CALL SERVICE
	// =================================================
	//
	// Markii JSON-ku sax noqdo, request-ka waxaa loo diraa
	// DoctorService.
	//
	// Service-ka ayaa mas'uul ka ah business logic-ka.
	//
	// doctor = Doctor-ka la abuuray
	// err    = haddii error dhacay
	doctor, err := h.service.CreateDoctor(req)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		// 400 Bad Request
		//
		// Error-ka Service-ka ayaa Client-ka loo dirayaa.
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	// SUCCESS RESPONSE
	// 201 Created waxaa loo isticmaalaa marka resource
	// cusub si successful ah loo abuuro.
	c.JSON(
		http.StatusCreated,
		gin.H{
			"success": true,
			"message": "doctor created successfully",

			// doctor waa xogta Doctor-ka cusub.
			"data": doctor,
		},
	)
}

// GET ALL DOCTORS
// GET /doctors
// Endpoint-kan wuxuu soo celinayaa dhammaan Doctors-ka.
//
// Flow:
//
// GET /doctors
//      ↓
// GetDoctors()
//      ↓
// DoctorService.GetDoctors()
//      ↓
// Repository
//      ↓
// Database

func (h *DoctorHandler) GetDoctors(c *gin.Context) {

	// Service-ka ayaa laga codsanayaa dhammaan Doctors-ka.
	//
	// doctors = list-ka Doctors-ka
	// err     = error haddii database/service problem dhacdo
	doctors, err := h.service.GetDoctors()

	// Haddii error dhaco.
	if err != nil {

		// 500 Internal Server Error
		//
		// Waxaa loo isticmaalaa marka server-ka gudaha
		// uu la kulmo error.
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"success": false,
				"message": err.Error(),

				// Empty array ayaa loo celinayaa data.
				"data": []interface{}{},
			},
		)

		return
	}

	// Haddii Doctors-ka si successful ah loo helo.
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "doctors fetched successfully",

			// doctors waa dhammaan Doctors-ka la helay.
			"data": doctors,
		},
	)
}

// DOCTOR DASHBOARD
// GET /doctors/:id/dashboard
// Endpoint-kan wuxuu soo celinayaa Dashboard-ka
// Doctor gaar ah.
// Tusaale:
// GET /doctors/5/dashboard
//
// Halka:
// 5 = Doctor ID
//
// Flow:
//
// GET /doctors/:id/dashboard
//
//	↓
//
// GetDoctorDashboard()
//
//	↓
//
// Get ID
//
//	↓
//
// DoctorService
//
//	↓
//
// Repository
//
//	↓
//
// Database
func (h *DoctorHandler) GetDoctorDashboard(c *gin.Context) {

	// =================================================
	// GET DOCTOR ID FROM URL
	// =================================================
	//
	// c.Param("id") wuxuu URL-ka ka soo qaadanayaa
	// value-ga ku jira :id.
	//
	// Tusaale:
	//
	// /doctors/5/dashboard
	//
	// c.Param("id") = "5"
	//
	// Laakiin "5" waa string.
	// Sidaas darteed strconv.Atoi ayaa loogu beddelayaa int.
	id, err := strconv.Atoi(
		c.Param("id"),
	)
	// Hubin:
	//
	// 1. Haddii ID-ga number uusan ahayn
	// 2. Ama ID-gu yahay 0 ama ka yar
	//
	// request-ka waa invalid.
	if err != nil || id <= 0 {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "invalid doctor id",
			},
		)

		return
	}

	// CALL SERVICE
	// Doctor ID-ga waxaa loo diraa Service-ka.
	//
	// Service-ka ayaa soo diyaarinaya Dashboard-ka.
	dashboard, err := h.service.GetDoctorDashboard(id)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	// SUCCESS RESPONSE
	// Dashboard-ka Doctor-ka ayaa Client-ka loo celinayaa.
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "doctor dashboard fetched successfully",
			"data":    dashboard,
		},
	)
}

// DOCTOR STATS
// GET /doctors/:id/stats
// Endpoint-kan wuxuu soo celinayaa statistics-ka
// Doctor gaar ah.
// Tusaale:
// GET /doctors/5/stats
// 5 = Doctor ID
func (h *DoctorHandler) GetDoctorStats(c *gin.Context) {

	// URL-ka waxaa laga soo qaadanayaa Doctor ID.
	//
	// c.Param("id") → string
	// strconv.Atoi() → int
	id, err := strconv.Atoi(
		c.Param("id"),
	)

	// Hubinta Doctor ID.
	//
	// ID waa inuu noqdaa number sax ah oo ka weyn 0.
	if err != nil || id <= 0 {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "invalid doctor id",
			},
		)

		return
	}

	// CALL SERVICE
	// Doctor ID-ga waxaa loo diraa Service-ka.
	// Service-ka wuxuu soo diyaarinayaa statistics-ka.
	stats, err := h.service.GetDoctorStats(id)

	// Haddii error dhaco.
	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	// SUCCESS RESPONSE
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "doctor stats fetched successfully",

			// stats = statistics-ka Doctor-ka.
			"data": stats,
		},
	)
}

// DOCTOR BOOKINGS
// GET /doctors/:id/bookings
// Endpoint-kan wuxuu soo celinayaa bookings-ka
// Doctor gaar ah.
//
// Tusaale:
//
// GET /doctors/5/bookings
//
// 5 = Doctor ID
//
// Flow:
//
// GET /doctors/:id/bookings
//
//	↓
//
// GetDoctorBookings()
//
//	↓
//
// Get Doctor ID
//
//	↓
//
// DoctorService
//
//	↓
//
// Repository
//
//	↓
//
// Database
func (h *DoctorHandler) GetDoctorBookings(c *gin.Context) {

	// =================================================
	// GET DOCTOR ID
	// =================================================
	//
	// c.Param("id") wuxuu URL-ka ka soo qaadanayaa ID-ga.
	//
	// Tusaale:
	//
	// /doctors/5/bookings
	//
	// c.Param("id") = "5"
	//
	// strconv.Atoi wuxuu "5" u beddelayaa 5 (int).
	id, err := strconv.Atoi(
		c.Param("id"),
	)

	// Hubinta ID-ga.
	//
	// Haddii ID-gu invalid yahay ama <= 0,
	// request-ka waa la diidayaa.
	if err != nil || id <= 0 {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "invalid doctor id",
			},
		)

		return
	}

	// CALL SERVICE
	// Doctor ID-ga waxaa loo diraa Service-ka.
	// Service-ka wuxuu soo raadinayaa bookings-ka
	// Doctor-kan leeyahay.
	bookings, err := h.service.GetDoctorBookings(id)

	// Haddii Service-ku error soo celiyo.
	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"success": false,
				"message": err.Error(),

				// Haddii error dhaco, empty array ayaa
				// loo celinayaa bookings.
				"data": []interface{}{},
			},
		)

		return
	}

	// SUCCESS RESPONSE
	// Bookings-ka Doctor-ka ayaa Client-ka loo celinayaa.
	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "doctor bookings fetched successfully",

			// bookings = dhammaan bookings-ka Doctor-ka.
			"data": bookings,
		},
	)
}

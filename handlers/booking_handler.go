package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"clinic-system/models"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// BOOKING HANDLER
// BookingHandler wuxuu qaabilaa HTTP requests-ka
// la xiriira Booking/Appointment.
// Shaqooyinka uu qabto:
// - Create Booking
// - Get All Bookings
// - Get Doctor Bookings
// - Get Booking By ID
// - Update Booking
// - Check In
// - Update Booking Status
// - Delete Booking
// - Search Bookings
// Flow:
// Client → Router → BookingHandler → BookingService
//        → Repository → Database
// =====================================================

type BookingHandler struct {

	// BookingService ayaa qabanaya business logic-ka Booking.
	//
	// Handler-ku database si toos ah uma taabanayo.
	service *services.BookingService
}

// NewBookingHandler wuxuu sameynayaa BookingHandler cusub.
//
// Waxaa loo gudbinayaa BookingService si Handler-ku
// ula xiriiro Service layer-ka.

func NewBookingHandler(
	service *services.BookingService,
) *BookingHandler {

	return &BookingHandler{
		service: service,
	}
}

// CREATE BOOKING
// POST /bookings
// Function-kan wuxuu abuuraa Booking cusub.
// Waxa uu sameynayo:
// 1. JSON request-ka ayuu akhriyaa.
// 2. Request-ka wuxuu u diraa BookingService.
// 3. Haddii uu guuleysto → 201 Created.
// 4. Haddii error dhaco → 400 Bad Request.
// Flow:
// Client → Handler → Service → Repository → Database

func (h *BookingHandler) CreateBooking(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa xogta
	// Booking-ka uu client-ku soo dirayo.
	var req models.CreateBookingRequest

	// ShouldBindJSON wuxuu JSON-ka request body-ga
	// u beddelayaa CreateBookingRequest.
	//
	// Haddii JSON-ku khaldan yahay → 400 Bad Request.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Booking request-ka waxaan u gudbineynaa
	// BookingService.
	//
	// Handler-ku business logic-ka laftiisa ma sameynayo.
	booking, err := h.service.CreateBooking(req)

	// Haddii Service-ku error soo celiyo,
	// request-ka waa la diidayaa.
	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii Booking-ka si guul leh loo sameeyo,
	// 201 Created ayaa loo celinayaa client-ka.
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "booking created successfully",
		"data":    booking,
	})
}

// GET ALL BOOKINGS
// GET /bookings
// GET /bookings?doctor_id=1
// Function-kan wuxuu soo qaadayaa Bookings-ka.
// Waxaa loo isticmaali karaa laba qaab:
// 1. GET /bookings
//    → dhammaan bookings
// 2. GET /bookings?doctor_id=1
//    → bookings-ka Doctor ID 1
// Flow:
// Client → Handler → Service → Repository → Database

func (h *BookingHandler) GetBookings(c *gin.Context) {

	// Default ahaan doctorID = 0.
	//
	// 0 waxay ka dhigan tahay in doctor gaar ah
	// aan la dooran.
	doctorID := 0

	// c.Query("doctor_id") wuxuu URL-ka ka soo
	// qaadayaa doctor_id.
	//
	// Tusaale:
	// /bookings?doctor_id=5
	//
	// doctorIDText = "5"
	doctorIDText := strings.TrimSpace(
		c.Query("doctor_id"),
	)

	// Haddii doctor_id la soo diray,
	// waxaan u beddelaynaa int.
	if doctorIDText != "" {

		id, err := strconv.Atoi(doctorIDText)

		// Haddii doctor_id uusan number ahayn
		// ama uu <= 0 yahay → request khaldan.
		if err != nil || id <= 0 {

			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "invalid doctor id",
			})

			return
		}

		// Doctor ID-ga saxda ah ayaan gelinaynaa doctorID.
		doctorID = id
	}

	// DoctorID waxaan u gudbineynaa Service.
	//
	// Haddii doctorID = 0 → dhammaan bookings.
	// Haddii doctorID = 5 → Doctor 5 bookings-kiisa.
	bookings, err := h.service.GetBookings(doctorID)

	// Haddii database/service error dhaco → 500.
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii wax walba sax yihiin → 200 OK.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "bookings fetched successfully",
		"data":    bookings,
	})
}

// GET DOCTOR BOOKINGS
// GET /doctors/bookings
// Function-kan wuxuu soo qaadayaa bookings-ka
// user-ka hadda login-gareysan.
// user_id waxaa laga soo qaadanayaa Middleware.
// Sidaas darteed URL-ka ID looma baahna.
// Flow:
// JWT Middleware
//      ↓
// user_id
//      ↓
// BookingHandler
//      ↓
// BookingService

func (h *BookingHandler) GetDoctorBookings(c *gin.Context) {

	// c.Get("user_id") wuxuu ka soo qaadayaa
	// user_id-ga Middleware-ku context-ka geliyay.
	userIDValue, exists := c.Get("user_id")

	// Haddii user_id uusan jirin,
	// user-ka lama authenticate-gareyn.
	if !exists {

		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "user not authenticated",
		})

		return
	}

	// Context-ka wuxuu soo celin karaa interface{}.
	// Sidaas darteed waxaan hubineynaa inuu yahay int.
	userID, ok := userIDValue.(int)

	// Haddii userID uusan int ahayn
	// ama uu <= 0 yahay → authentication error.
	if !ok || userID <= 0 {

		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "invalid user id",
		})

		return
	}

	// User ID-ga waxaan u gudbineynaa Service
	// si loo soo helo bookings-ka user-kaas.
	bookings, err := h.service.GetBookingsByUserID(userID)

	// Haddii error dhaco → 500.
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Bookings-ka user-ka login-gareysan ayaa la soo celinayaa.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "doctor bookings fetched successfully",
		"data":    bookings,
	})
}

// GET BOOKING BY ID
// GET /bookings/:id
// Function-kan wuxuu soo helayaa hal Booking
// iyadoo la isticmaalayo Booking ID.
//
// Tusaale:
// GET /bookings/10
//
// ID = 10

func (h *BookingHandler) GetBookingByID(c *gin.Context) {

	// c.Param("id") wuxuu ID-ga ka soo qaadayaa URL-ka.
	//
	// Tusaale:
	// /bookings/10
	//
	// c.Param("id") = "10"
	id, err := strconv.Atoi(c.Param("id"))

	// URL ID-ga wuxuu ku yimaadaa string.
	// Atoi wuxuu string-ka u beddelayaa int.
	//
	// Haddii ID-gu number ahayn ama <= 0 yahay → 400.
	if err != nil || id <= 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid booking id",
		})

		return
	}

	// Booking ID-ga waxaan u gudbineynaa Service.
	booking, err := h.service.GetBookingByID(id)

	// Haddii Booking-ka aan la helin.
	if err != nil {

		// Haddii error-ku yahay "booking not found"
		// waxaan siinaynaa 404 Not Found.
		if err.Error() == "booking not found" {

			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "booking not found",
			})

			return
		}

		// Error kale haddii uu dhaco → 500.
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Booking-ka la helay → 200 OK.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "booking fetched successfully",
		"data":    booking,
	})
}

// GET BOOKING PATIENT + DOCTOR
// GET /bookings/:id/patient-doctor
// Function-kan wuxuu soo helayaa xogta Patient-ka
// iyo Doctor-ka ku xiran Booking gaar ah.
// Tusaale:
// GET /bookings/10/patient-doctor

func (h *BookingHandler) GetBookingPatientDoctor(c *gin.Context) {

	// Booking ID-ga URL-ka ayaan ka soo qaadaynaa.
	id, err := strconv.Atoi(c.Param("id"))

	// Hubi in ID-gu sax yahay.
	if err != nil || id <= 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid booking id",
		})

		return
	}

	// Booking ID-ga Service ayaan u gudbineynaa
	// si loo helo Patient + Doctor information.
	data, err := h.service.GetBookingPatientDoctor(id)

	// Haddii Booking-ka la waayo → 404.
	if err != nil {

		if err.Error() == "booking not found" {

			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "booking not found",
			})

			return
		}

		// Error kale → 500.
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Patient + Doctor data ayaa la celinayaa.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "booking patient and doctor fetched successfully",
		"data":    data,
	})
}

// UPDATE BOOKING
// PUT /bookings/:id
// Function-kan wuxuu cusbooneysiiyaa Booking jira.
// Tusaale:
// PUT /bookings/10
// ID-ga URL-ka ayaa loo isticmaalaa Booking-ka
// la doonayo in la update-gareeyo.

func (h *BookingHandler) UpdateBooking(c *gin.Context) {

	// Booking ID-ga URL-ka ayaan soo qaadaneynaa.
	id, err := strconv.Atoi(c.Param("id"))

	// Hubi ID-ga.
	if err != nil || id <= 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid booking id",
		})

		return
	}

	// Variable-kan wuxuu qaabilayaa xogta cusub
	// ee Booking-ka.
	var req models.UpdateBookingRequest

	// JSON-ka request body-ga ayaan bind-gareynaa.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// ID-ga URL-ka ayaan ku daraynaa request-ka.
	//
	// Tusaale:
	// PUT /bookings/10
	//
	// req.ID = 10
	req.ID = id

	// Request-ka update-ka waxaan u gudbineynaa Service.
	booking, err := h.service.UpdateBooking(req)

	// Haddii error dhaco.
	if err != nil {

		// Haddii Booking-ka uusan jirin → 404.
		if err.Error() == "booking not found" {

			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "booking not found",
			})

			return
		}

		// Error kale → 400.
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Booking-ka la update-gareeyay ayaa la celinayaa.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "booking updated successfully",
		"data":    booking,
	})
}

// CHECK IN
// PATCH /bookings/:id/check-in
// Function-kan wuxuu Check-In u sameeyaa Booking.
// Tusaale:
// PATCH /bookings/10/check-in
// Waxaa loo isticmaalaa marka Patient-ku yimaado
// appointment-kiisa.

func (h *BookingHandler) CheckInBooking(c *gin.Context) {

	// Booking ID-ga URL-ka ayaan soo qaadaneynaa.
	id, err := strconv.Atoi(c.Param("id"))

	// Hubi ID-ga.
	if err != nil || id <= 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid booking id",
		})

		return
	}

	// Check-In request-ka waxaan u gudbineynaa Service.
	if err := h.service.CheckIn(id); err != nil {

		// Haddii Booking-ka uusan jirin → 404.
		if err.Error() == "booking not found" {

			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "booking not found",
			})

			return
		}

		// Error kale → 400.
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Check-In haddii uu guuleysto → 200.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "booking checked-in successfully",
	})
}

// UPDATE STATUS
// PATCH /bookings/:id/status
// Function-kan wuxuu beddelayaa Status-ka Booking.
// Tusaale:
// PATCH /bookings/10/status
// Body:
// {
//     "status": "confirmed"

func (h *BookingHandler) UpdateBookingStatus(c *gin.Context) {

	// Booking ID-ga URL-ka ayaan soo qaadaneynaa.
	id, err := strconv.Atoi(c.Param("id"))

	// Hubi ID-ga.
	if err != nil || id <= 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid booking id",
		})

		return
	}

	// Variable-kan wuxuu qaabilayaa status-ka cusub.
	var req models.UpdateBookingStatusRequest

	// JSON body-ga ayaan bind-gareynaa.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Booking ID iyo status-ka cusub waxaan u gudbineynaa Service.
	if err := h.service.UpdateStatus(id, req.Status); err != nil {

		// Haddii Booking-ka la waayo → 404.
		if err.Error() == "booking not found" {

			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "booking not found",
			})

			return
		}

		// Error kale → 400.
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Status-ka haddii si guul leh loo update-gareeyo → 200.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "booking status updated successfully",
	})
}

// DELETE BOOKING
// DELETE /bookings/:id
// Function-kan wuxuu tirtiraa Booking.
// Tusaale:
// DELETE /bookings/10
// ID = 10

func (h *BookingHandler) DeleteBooking(c *gin.Context) {

	// Booking ID-ga URL-ka ayaan soo qaadaneynaa.
	id, err := strconv.Atoi(c.Param("id"))

	// Hubi ID-ga.
	if err != nil || id <= 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid booking id",
		})

		return
	}

	// ID-ga waxaan u gudbineynaa Service
	// si Booking-ka loo tirtiro.
	if err := h.service.DeleteBooking(id); err != nil {

		// Haddii Booking-ka uusan jirin → 404.
		if err.Error() == "booking not found" {

			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "booking not found",
			})

			return
		}

		// Error kale → 500.
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii la tirtiro → 200 OK.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "booking deleted successfully",
	})
}

// SEARCH BOOKINGS
// GET /bookings/search?search=Ahmed
// Function-kan wuxuu raadiyaa Bookings.
// Tusaale:
// GET /bookings/search?search=Ahmed
// "Ahmed" waxaa laga raadin karaa xogta Booking-ka
// iyadoo ku xiran logic-ga Service/Repository.

func (h *BookingHandler) SearchBookings(c *gin.Context) {

	// c.Query("search") wuxuu URL-ka ka soo qaadayaa
	// search keyword-ka.
	//
	// Tusaale:
	// /bookings/search?search=Ahmed
	//
	// search = "Ahmed"
	search := strings.TrimSpace(
		c.Query("search"),
	)

	// Haddii search keyword-ku madhan yahay,
	// request-ku ma shaqeynayo.
	if search == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "search keyword is required",
		})

		return
	}

	// Search keyword-ka waxaan u gudbineynaa Service.
	bookings, err := h.service.SearchBookings(search)

	// Haddii error dhaco → 500.
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii search-ku guuleysto → 200 OK.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "search completed successfully",
		"data":    bookings,
	})
}

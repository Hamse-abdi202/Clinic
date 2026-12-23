package handlers

import (
	"net/http"
	"strconv"

	"clinic-system/models"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// LabHandler waa Handler-ka qaybta Laboratory-ga.
// Handler-ku wuxuu qaabilaa HTTP request-ka,
// kadibna wuxuu request-ka u diraa Service-ka.
//
// Flow:
// Router → Handler → Service → Repository → Database
type LabHandler struct {
	service services.LabService
}

// NewLabHandler wuxuu sameynayaa LabHandler cusub.
// Waxaa loo gudbinayaa LabService si Handler-ku ula xiriiro Service layer-ka.
func NewLabHandler(service services.LabService) *LabHandler {
	return &LabHandler{
		service: service,
	}
}

// CREATE LAB REQUEST
// POST /lab-requests
// Function-kan wuxuu abuuraa Lab Request cusub.
// Waxa uu sameynayo:
// 1. JSON request-ka ayuu akhriyaa.
// 2. Wuxuu hubiyaa BookingID, PatientName iyo TestName.
// 3. Wuxuu request-ka u diraa Service.
// 4. Haddii la sameeyo → wuxuu soo celiyaa 201 Created.
// Flow:
// Client → Router → CreateLabRequest → Service → Repository → DB

func (h *LabHandler) CreateLabRequest(c *gin.Context) {

	// Waxaan sameynaynaa variable qaabilaya
	// xogta uu client-ku soo dirayo.
	var req models.CreateLabRequest

	// ShouldBindJSON wuxuu JSON-ka request body-ga
	// u beddelayaa CreateLabRequest struct.
	//
	// Haddii JSON-ku khaldan yahay → 400 Bad Request.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// BookingID waa inuu ka weyn yahay 0.
	// Sababtu waa in Lab Request uu ku xiran yahay Booking.
	if req.BookingID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "booking_id is required",
		})
		return
	}

	// PatientName waa muhiim marka Lab Request la sameynayo.
	// Haddii uusan jirin → request-ka waa la diidayaa.
	if req.PatientName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "patient_name is required",
		})
		return
	}

	// TestName wuxuu sheegayaa test-ka bukaanka loo diray.
	// Tusaale: Blood Test, CBC, Malaria Test iwm.
	if req.TestName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "test_name is required",
		})
		return
	}

	// Hadda Handler-ku wuxuu request-ka u gudbinayaa Service layer.
	// Handler-ku database si toos ah uma taabanayo.
	labRequest, err := h.service.CreateLabRequest(&req)

	// Haddii Service-ku error soo celiyo → 400 Bad Request.
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Haddii Lab Request si guul leh loo sameeyo,
	// waxaan client-ka u celinaynaa 201 Created.
	c.JSON(http.StatusCreated, gin.H{
		"message": "lab request created successfully",
		"data":    labRequest,
	})
}

// GET ALL LAB REQUESTS
// GET /lab-requests
// Function-kan wuxuu soo qaadayaa dhammaan Lab Requests.
// Flow:
// Client → Router → Handler → Service → Repository → DB
func (h *LabHandler) GetLabRequests(c *gin.Context) {

	// Waxaan Service-ka ka codsanaynaa dhammaan Lab Requests.
	labRequests, err := h.service.GetLabRequests()

	// Haddii database/service error dhaco,
	// waxaan soo celineynaa 500 Internal Server Error.
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Haddii wax walba sax yihiin → 200 OK.
	// data waxaa ku jira dhammaan Lab Requests.
	c.JSON(http.StatusOK, gin.H{
		"data": labRequests,
	})
}

// GET LAB REQUEST BY ID
// GET /lab-requests/:id
// Function-kan wuxuu soo helayaa hal Lab Request
// iyadoo la isticmaalayo ID.
//
// Tusaale:
// GET /lab-requests/5

func (h *LabHandler) GetLabRequestByID(c *gin.Context) {

	// c.Param("id") wuxuu ka soo qaadayaa ID-ga URL-ka.
	//
	// Tusaale:
	// /lab-requests/5
	id, err := strconv.Atoi(c.Param("id"))

	// URL ID-ga wuxuu ku yimaadaa string.
	// strconv.Atoi wuxuu string-ka u beddelayaa int.
	// Haddii ID-gu number ahayn ama uu <= 0 yahay,
	// request-ka waa khalad.
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid lab request id",
		})
		return
	}

	// ID-ga waxaan u gudbineynaa Service-ka
	// si uu Lab Request-ka uga soo raadiyo Repository/Database.
	labRequest, err := h.service.GetLabRequestByID(id)

	// Haddii Lab Request-ka aan la helin ama error dhaco,
	// waxaan soo celineynaa 404 Not Found.
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Haddii la helo → 200 OK.
	c.JSON(http.StatusOK, gin.H{
		"data": labRequest,
	})
}

// ADD LAB RESULT
// Function-kan wuxuu ku daraa Result-ka Lab Request.
// Tusaale:
// Lab Request:
// Result:
// Hemoglobin = Normal
// Flow:
// Client → Handler → Service → Repository → DB
func (h *LabHandler) AddLabResult(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa xogta
	// Lab Result-ka laga soo dirayo client-ka.
	var req models.AddLabResultRequest

	// JSON-ka request body-ga ayaan u beddelaynaa struct.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// LabResult waa inuu leeyahay LabRequestID.
	// Tani waxay sheegaysaa request-ka result-ku leeyahay.
	if req.LabRequestID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "lab_request_id is required",
		})
		return
	}

	// Result-ka laftiisa waa inuu jiraa.
	// Tusaale: "Positive", "Negative", "Normal", iwm.
	if req.Result == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "result is required",
		})
		return
	}

	// Request-ka waxaan u gudbineynaa Service layer.
	labResult, err := h.service.AddLabResult(&req)

	// Haddii Service-ku error soo celiyo → 400 Bad Request.
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Haddii Result-ka si guul leh loo geliyo → 201 Created.
	c.JSON(http.StatusCreated, gin.H{
		"message": "lab result added successfully",
		"data":    labResult,
	})
}

// GET ALL LAB RESULTS
// GET /lab-results
// Function-kan wuxuu soo qaadayaa dhammaan Lab Results.
//
// Waxaa laga heli karaa:
// - Patient
// - Doctor
// - Test Name
// - Result
// - Status
// - Booking

func (h *LabHandler) GetLabResults(c *gin.Context) {

	// Service-ka waxaan ka codsanaynaa dhammaan Lab Results.
	labResults, err := h.service.GetLabResults()

	// Haddii error dhaco → 500 Internal Server Error.
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Haddii wax walba sax yihiin → 200 OK.
	c.JSON(http.StatusOK, gin.H{
		"data": labResults,
	})
}

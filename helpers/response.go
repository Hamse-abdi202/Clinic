package utils

import "github.com/gin-gonic/gin"

// =====================================================
// RESPONSE
// =====================================================

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Count   *int        `json:"count,omitempty"`
}

// =====================================================
// GIN RESPONSE
// =====================================================

func Respond(
	c *gin.Context,
	status int,
	success bool,
	message string,
	data interface{},
	errMsg ...string,
) {
	resp := Response{
		Success: success,
		Message: message,
		Data:    data,
	}

	if len(errMsg) > 0 && errMsg[0] != "" {
		resp.Error = errMsg[0]
	}

	c.JSON(status, resp)
}

// =====================================================
// PAYMENT STATUS
// =====================================================

func CalculatePaymentStatus(
	amount float64,
	paid float64,
	discount float64,
) (
	status string,
	remaining float64,
	canExit bool,
) {

	// Final amount
	final := amount - discount

	if final < 0 {
		final = 0
	}

	// Remaining balance
	remaining = final - paid

	canExit = false

	// Fully paid
	if remaining <= 0 {
		status = "paid"
		remaining = 0
		canExit = true

		return
	}

	// Partially paid
	if paid > 0 {
		status = "partial"
		return
	}

	// Not paid
	status = "unpaid"

	return
}

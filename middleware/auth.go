package middleware

import (
	"net/http"
	"strings"

	utils "clinic-system/helpers"

	"github.com/gin-gonic/gin"
)

// =====================================================
// AUTH MIDDLEWARE
// =====================================================
//
// Middleware-ku kaliya wuxuu:
// 1. Akhriyaa Authorization header
// 2. Hubiyaa Bearer token
// 3. Validate-gareeyaa token
// 4. Claims ku kaydiyaa Gin Context
// 5. U gudbiyaa request-ka handler-ka
//
// Business logic halkan ma jiro.
// Database halkan ma jiro.
// =====================================================

func Auth() gin.HandlerFunc {

	return func(c *gin.Context) {

		// =================================================
		// 1. GET AUTHORIZATION HEADER
		// =================================================

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"success": false,
					"message": "missing token",
				},
			)

			c.Abort()
			return
		}

		// =================================================
		// 2. CHECK BEARER TOKEN
		// =================================================

		parts := strings.Fields(authHeader)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"success": false,
					"message": "invalid authorization header",
				},
			)

			c.Abort()
			return
		}

		token := parts[1]

		// =================================================
		// 3. VALIDATE TOKEN
		// =================================================

		userID, role, err :=
			utils.ValidateAccessToken(token)

		if err != nil {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"success": false,
					"message": "invalid or expired token",
				},
			)

			c.Abort()
			return
		}

		// =================================================
		// 4. SAVE CLAIMS
		// =================================================

		c.Set("user_id", userID)
		c.Set("role", role)

		// =================================================
		// 5. CONTINUE
		// =================================================

		c.Next()
	}
}

package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// =====================================================
// AUTHORIZE MIDDLEWARE
// =====================================================
//
// Middleware-ku kaliya wuxuu:
// 1. Ka akhriyaa role-ka Gin Context
// 2. Hubiyaa in role-ka loo oggol yahay
// 3. Haddii uu sax yahay → c.Next()
// 4. Haddii uusan sax ahayn → 403
//
// Authentication-ka Auth() ayaa qabanaya.
// Database iyo business logic halkan ma jiraan.
// =====================================================

func Authorize(allowedRoles ...string) gin.HandlerFunc {

	return func(c *gin.Context) {

		// =================================================
		// 1. GET USER ROLE
		// =================================================

		userRole, exists := c.Get("role")

		if !exists {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"success": false,
					"message": "unauthorized",
				},
			)

			c.Abort()
			return
		}

		// =================================================
		// 2. ROLE → STRING
		// =================================================

		role, ok := userRole.(string)

		if !ok || role == "" {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"success": false,
					"message": "invalid user role",
				},
			)

			c.Abort()
			return
		}

		// =================================================
		// 3. CHECK ALLOWED ROLES
		// =================================================

		for _, allowedRole := range allowedRoles {

			if role == allowedRole {

				c.Next()
				return
			}
		}

		// =================================================
		// 4. FORBIDDEN
		// =================================================

		c.JSON(
			http.StatusForbidden,
			gin.H{
				"success": false,
				"message": "forbidden",
			},
		)

		c.Abort()
	}
}

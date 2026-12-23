package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// =====================================================
// REQUIRE ROLE MIDDLEWARE
// =====================================================
//
// Shaqadiisu waa:
// 1. Role-ka ka akhriyo Gin Context
// 2. Hubiyo role-ka loo oggol yahay
// 3. Haddii uu sax yahay → c.Next()
// 4. Haddii uusan sax ahayn → 403
//
// Auth() ayaa token-ka hubinaya.
// RequireRole() kaliya role ayuu hubinayaa.
// =====================================================

func RequireRole(roles ...string) gin.HandlerFunc {

	return func(c *gin.Context) {

		// =================================================
		// 1. GET ROLE FROM GIN CONTEXT
		// =================================================

		value, exists := c.Get("role")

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

		userRole, ok := value.(string)

		if !ok || userRole == "" {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"success": false,
					"message": "role missing",
				},
			)

			c.Abort()
			return
		}

		// =================================================
		// 3. CHECK ALLOWED ROLES
		// =================================================

		for _, role := range roles {

			if userRole == role {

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

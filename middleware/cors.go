package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// =====================================================
// CORS MIDDLEWARE
// =====================================================

func CORS() gin.HandlerFunc {

	config := cors.Config{

		// -------------------------------------------------
		// FRONTEND
		// -------------------------------------------------

		AllowOrigins: []string{
			"http://localhost:5173",
			"http://localhost:8001",
			"http://127.0.0.1:5173",
			"http://127.0.0.1:8001",
		},

		// -------------------------------------------------
		// METHODS
		// -------------------------------------------------

		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
			"HEAD",
		},

		// -------------------------------------------------
		// HEADERS
		// -------------------------------------------------

		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Requested-With",
		},

		// -------------------------------------------------
		// EXPOSE HEADERS
		// -------------------------------------------------

		ExposeHeaders: []string{
			"Content-Length",
		},

		// -------------------------------------------------
		// CREDENTIALS
		// -------------------------------------------------

		AllowCredentials: true,

		// -------------------------------------------------
		// CACHE PREFLIGHT
		// -------------------------------------------------

		MaxAge: 12 * time.Hour,
	}

	return cors.New(config)
}

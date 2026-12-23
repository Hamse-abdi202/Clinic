package handlers

import (
	"fmt"
	"net/http"

	"clinic-system/models"
	"clinic-system/services"

	"github.com/gin-gonic/gin"
)

// =====================================================
// AUTH HANDLER
// =====================================================
//
// AuthHandler wuxuu qaabilaa HTTP requests-ka la xiriira
// authentication iyo password management.
//
// Shaqooyinka uu qabto:
// - Register
// - Login
// - Verify Login OTP
// - Refresh Token
// - Forgot Password
// - Verify Reset OTP
// - Reset Password
// - Logout
//
// Flow:
// Client → Router → AuthHandler → Service → Repository → Database
// =====================================================

type AuthHandler struct {
	// AuthService wuxuu qabtaa authentication-ka guud
	// sida Register, Login, OTP, Refresh Token iyo Logout.
	authService services.AuthService

	// PasswordService wuxuu qabtaa password-ka,
	// sida Forgot Password, Verify Reset OTP iyo Reset Password.
	passwordService *services.PasswordService
}

// =====================================================
// CONSTRUCTOR
// =====================================================
// NewAuthHandler wuxuu sameynayaa AuthHandler cusub.
// Waxaa loo baahan yahay:
// 1. AuthService
// 2. PasswordService
// Labada service ayaa Handler-ka siinaya awood uu
// ugu gudbiyo requests-ka Service layer-ka.

func NewAuthHandler(
	authService services.AuthService,
	passwordService *services.PasswordService,
) *AuthHandler {

	return &AuthHandler{
		authService:     authService,
		passwordService: passwordService,
	}
}

// =====================================================
// REGISTER
// POST /auth/register
// Function-kan wuxuu qaabilaa request-ka user cusub
// marka uu doonayo inuu account sameysto.
// Waxa uu sameynayo:
// 1. JSON request-ka ayuu akhriyaa.
// 2. Wuxuu hubiyaa in JSON-ku sax yahay.
// 3. Request-ka wuxuu u diraa AuthService.
// 4. Haddii uu guuleysto → 201 Created.
// Flow:
// Client → Register Handler → AuthService → Repository → DB

func (h *AuthHandler) Register(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa xogta
	// user-ka uu soo dirayo marka uu register sameynayo.
	var req models.RegisterRequest

	// ShouldBindJSON wuxuu JSON-ka request body-ga
	// u beddelayaa models.RegisterRequest.
	// Haddii JSON-ku khaldan yahay → 400 Bad Request.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Request-ka waxaan u gudbineynaa AuthService.
	// Handler-ku database si toos ah uma taabanayo.
	if err := h.authService.Register(req); err != nil {

		// Error-ka terminal-ka ayaan ku daabacaynaa
		// si developer-ku u arko waxa khaldamay.
		fmt.Println("❌ REGISTER ERROR:", err)

		// Haddii registration-ku fashilmo,
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii registration-ku guuleysto,
	// 201 Created ayaa loo celinayaa client-ka.
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "registration successful",
	})
}

// =====================================================
// LOGIN
// POST /auth/login
// Function-kan wuxuu qaabilaa login request.
// Waxa uu sameynayo:
// 1. Email iyo password ayuu qaataa.
// 2. JSON-ka ayuu hubiyaa.
// 3. AuthService ayuu u diraa.
// 4. Haddii login-ku sax yahay → OTP ayaa la diraa.
// 5. Haddii uu khaldan yahay → 401 Unauthorized.
// Flow:
// Client → Login Handler → AuthService → Repository → DB
func (h *AuthHandler) Login(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa
	// email-ka iyo password-ka user-ka.
	var req models.LoginRequest

	// JSON-ka request body-ga ayaan u beddelaynaa
	// models.LoginRequest.
	if err := c.ShouldBindJSON(&req); err != nil {

		// Error-ka JSON-ka terminal-ka ayaan ku daabacaynaa.
		fmt.Println("❌ LOGIN JSON ERROR:", err)

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// =================================================
	// LOGIN DEBUG INFORMATION
	// Waxaan daabacaynaa email-ka iyo dhererka password-ka.
	// Password-ka laftiisa lama daabacayo,
	// sababtoo ah password waa xog xasaasi ah.
	fmt.Println("========================================")
	fmt.Println(" LOGIN REQUEST")
	fmt.Println(" EMAIL:", req.Email)
	fmt.Println(" PASSWORD LENGTH:", len(req.Password))

	// Login request-ka waxaan u gudbineynaa AuthService.
	if err := h.authService.Login(req); err != nil {

		// Error-ka terminal-ka ayaan ku daabacaynaa.
		fmt.Println("❌ LOGIN ERROR:", err)

		// Login haddii uu fashilmo,
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii login-ku guuleysto,
	// AuthService wuxuu bilaabay OTP process-ka.
	fmt.Println("✅ LOGIN SERVICE SUCCESS")
	fmt.Println("========================================")

	// Client-ka waxaan u sheegaynaa in OTP la diray.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "OTP sent successfully",
	})
}

// =====================================================
// VERIFY LOGIN OTP
// POST /auth/verify-otp
// Function-kan wuxuu hubiyaa OTP-ga login-ka.
// Waxa uu sameynayo:
// 1. Email/OTP request-ka ayuu qaataa.
// 2. JSON-ka ayuu hubiyaa.
// 3. AuthService ayuu u diraa.
// 4. Service-ku wuxuu hubiyaa OTP-ga.
// 5. Haddii sax yahay → result/token ayaa soo noqda.
// Flow:
// Client → VerifyOTP Handler → AuthService → DB

func (h *AuthHandler) VerifyOTP(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa
	// xogta OTP verification-ka.
	var req models.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// OTP-ga waxaan u gudbineynaa AuthService
	// si loo hubiyo inuu sax yahay.
	result, err := h.authService.VerifyOTP(req)

	// Haddii OTP-gu khaldan yahay ama uu dhacay,
	// 401 Unauthorized ayaa la celinayaa.
	if err != nil {

		fmt.Println("❌ VERIFY OTP ERROR:", err)

		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii OTP-gu sax yahay,
	// result-ka Service-ka ayaa client-ka loo celinayaa.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "OTP verified successfully",
		"data":    result,
	})
}

// REFRESH TOKEN
// POST /auth/refresh
// Function-kan wuxuu isticmaalaa Refresh Token
// si loo helo Access Token cusub.
// Flow:
// Client → Refresh Handler → AuthService → New Access Token
// =====================================================

type RefreshRequest struct {
	// RefreshToken waa token-ka loo isticmaalo
	// in Access Token cusub lagu sameeyo.
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *AuthHandler) Refresh(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa Refresh Token-ka.
	var req RefreshRequest

	// JSON-ka request body-ga ayaan bind-gareynaa.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Refresh Token-ka waxaan u gudbineynaa AuthService.
	// Service-ku wuxuu hubinayaa token-ka
	// kadibna Access Token cusub ayuu sameynayaa.
	accessToken, err := h.authService.Refresh(
		req.RefreshToken,
	)

	// Haddii Refresh Token-ku khaldan yahay,
	// 401 Unauthorized ayaa la celinayaa.
	if err != nil {

		fmt.Println("❌ REFRESH ERROR:", err)

		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii uu guuleysto,
	// Access Token-ka cusub ayaa client-ka loo celinayaa.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "access token refreshed successfully",
		"data": gin.H{
			"access_token": accessToken,
		},
	})
}

// FORGOT PASSWORD
// POST /auth/forgot-password
// Function-kan waxaa isticmaala user-ka
// marka uu illoobo password-kiisa.
// Waxa uu sameynayo:
// 1. Email ayuu qaataa.
// 2. Email-ka ayuu hubiyaa.
// 3. PasswordService ayuu u diraa.
// 4. Service-ku wuxuu diraa Reset OTP.
// Flow:
// Client → Handler → PasswordService → Repository/Email
type ForgotPasswordRequest struct {
	// binding:"required,email" wuxuu hubinayaa
	// in email-ku jiro oo uu yahay email sax ah.
	Email string `json:"email" binding:"required,email"`
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa email-ka user-ka.
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Waxaan hubineynaa in PasswordService la sameeyay.
	// Haddii uusan jirin, password reset lama qaban karo.
	if h.passwordService == nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "password service is not configured",
		})

		return
	}

	// Email-ka waxaan u gudbineynaa PasswordService.
	// Service-ku wuxuu bilaabayaa Forgot Password process-ka.
	if err := h.passwordService.ForgotPassword(
		req.Email,
	); err != nil {

		fmt.Println("❌ FORGOT PASSWORD ERROR:", err)

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii request-ku guuleysto,
	// Reset OTP ayaa loo diray email-ka.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "password reset OTP sent successfully",
	})
}

// VERIFY RESET OTP
// POST /auth/verify-reset-otp
// Function-kan wuxuu hubiyaa OTP-ga loo diray
// user-ka marka uu password-ka illoobo.
// Flow:
// Client → Handler → PasswordService → Verify OTP
type VerifyResetOTPRequest struct {

	// Email-ka user-ka.
	Email string `json:"email" binding:"required,email"`

	// OTP-ga password reset-ka.
	OTP string `json:"otp" binding:"required"`
}

func (h *AuthHandler) VerifyResetOTP(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa Email iyo OTP.
	var req VerifyResetOTPRequest

	// JSON-ka request body-ga ayaan bind-gareynaa.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Hubi in PasswordService la configured gareeyay.
	if h.passwordService == nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "password service is not configured",
		})

		return
	}

	// Email iyo OTP waxaan u gudbineynaa PasswordService.
	if err := h.passwordService.VerifyResetOTP(
		req.Email,
		req.OTP,
	); err != nil {

		fmt.Println("❌ VERIFY RESET OTP ERROR:", err)

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii OTP-gu sax yahay,
	// user-ku wuxuu u gudbi karaa password reset.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "reset OTP verified successfully",
	})
}

// RESET PASSWORD
// POST /auth/reset-password
// Function-kan wuxuu beddelayaa password-kii hore
// kadib marka Reset OTP la xaqiijiyo.
// Waxaa loo baahan yahay:
// - Email
// - OTP
// - New Password
// Flow:
// Client → Handler → PasswordService → Repository → DB
type ResetPasswordRequest struct {

	// Email-ka account-ka.
	Email string `json:"email" binding:"required,email"`

	// OTP-ga password reset-ka.
	OTP string `json:"otp" binding:"required"`

	// Password-ka cusub.
	// min=6 wuxuu sheegayaa inuu ugu yaraan 6 characters noqdo.
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa
	// xogta password reset-ka.
	var req ResetPasswordRequest

	// JSON-ka request body-ga ayaan bind-gareynaa.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Hubi in PasswordService uu diyaar yahay.
	if h.passwordService == nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "password service is not configured",
		})

		return
	}

	// Email, OTP iyo password-ka cusub
	// waxaan u gudbineynaa PasswordService.
	if err := h.passwordService.ResetPassword(
		req.Email,
		req.OTP,
		req.NewPassword,
	); err != nil {

		fmt.Println("❌ RESET PASSWORD ERROR:", err)

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii password-ka si guul leh loo beddelo,
	// 200 OK ayaa loo celinayaa.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "password reset successfully",
	})
}

// LOGOUT
// POST /auth/logout
// Function-kan wuxuu logout-gareeyaa user-ka.
// Waxa uu sameynayo:
// 1. Token ayuu qaataa.
// 2. JSON-ka ayuu hubiyaa.
// 3. Token-ka wuxuu u diraa AuthService.
// 4. Service-ku wuxuu sameeyaa logout.
// 5. Haddii uu guuleysto → 200 OK.
// Flow:
// Client → Handler → AuthService → Token/Database
type LogoutRequest struct {

	// Token-ka user-ka loo logout-gareynayo.
	Token string `json:"token" binding:"required"`
}

func (h *AuthHandler) Logout(c *gin.Context) {

	// Variable-kan wuxuu qaabilayaa token-ka.
	var req LogoutRequest

	// JSON-ka request body-ga ayaan bind-gareynaa.
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
			"error":   err.Error(),
		})

		return
	}

	// Token-ka waxaan u gudbineynaa AuthService.
	// Handler-ku laftiisa logout logic ma sameynayo.
	if err := h.authService.Logout(
		req.Token,
	); err != nil {

		fmt.Println("❌ LOGOUT ERROR:", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	// Haddii logout-ku guuleysto → 200 OK.
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "logout successful",
	})
}

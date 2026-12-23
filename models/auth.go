package models

// =====================================================
// REGISTER REQUEST
// =====================================================

type RegisterRequest struct {
	Name       string `json:"name" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=6"`
	Phone      string `json:"phone" binding:"required"`
	MotherName string `json:"mother_name"`
	Address    string `json:"address"`
}

// =====================================================
// LOGIN REQUEST
// =====================================================

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// =====================================================
// VERIFY OTP REQUEST
// =====================================================

type VerifyOTPRequest struct {
	Email string `json:"email" binding:"required,email"`
	OTP   string `json:"otp" binding:"required"`
}

// =====================================================
// LOGIN RESPONSE
// =====================================================

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

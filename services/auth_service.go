package services

import (
	"errors"
	"log"
	"strings"
	"time"

	utils "clinic-system/helpers"
	"clinic-system/models"
	"clinic-system/repository"
)

// AUTH SERVICE INTERFACE
// AuthService waa interface qeexaya dhammaan shaqooyinka
// authentication-ka.
// Handler-ku wuxuu la xiriirayaa interface-kan halkii uu
// si toos ah ula xiriiri lahaa implementation-ka.
// Flow:
// Handler
//    ↓
// AuthService
//    ↓
// AuthRepository
//    ↓
// PostgreSQL

type AuthService interface {

	// Register wuxuu abuuraa user cusub.
	Register(req models.RegisterRequest) error

	// Login wuxuu hubiyaa email iyo password,
	// kadibna wuxuu abuuraa oo diraa OTP.
	Login(req models.LoginRequest) error

	// VerifyOTP wuxuu hubiyaa OTP-ga user-ka,
	// kadibna wuxuu soo saaraa Access Token iyo Refresh Token.
	VerifyOTP(req models.VerifyOTPRequest,) (*models.LoginResponse, error)

	// Refresh wuxuu isticmaalaa Refresh Token
	// si loo sameeyo Access Token cusub.
	Refresh(refreshToken string) (string, error)

	// Logout wuxuu token-ka gelinayaa blacklist.
	Logout(token string) error
}

// AUTH SERVICE IMPLEMENTATION
// authService waa implementation-ka AuthService.
// repo wuxuu hayaa AuthRepository,
// kaas oo Service-ku ugu isticmaalo database-ka.

type authService struct {

	// repo wuxuu isku xirayaa Service-ka iyo Repository-ga.
	repo repository.AuthRepository
}

// CONSTRUCTOR
// NewAuthService wuxuu abuuraa AuthService cusub.
// Repository-ga ayaa constructor-ka lagu siinayaa.
// Tusaale:
// authService := NewAuthService(authRepository)

func NewAuthService(
	repo repository.AuthRepository,
) AuthService {

	return &authService{
		repo: repo,
	}
}



func (s *authService) Register(req models.RegisterRequest,) error {

	

	req.Email = strings.TrimSpace(strings.ToLower(req.Email),)

	req.Password = strings.TrimSpace(req.Password,)
	if req.Email == "" {
		return errors.New("email is required")
	}

	// Password-ku waa inuu leeyahay ugu yaraan
	// 6 characters.
	if len(req.Password) < 6 {
		return errors.New(
			"password must be at least 6 characters",
		)
	}

	// CHECK EMAIL EXISTS
	// Database-ka ayaa laga hubinayaa haddii email-kan
	// horey user ugu jiro.

	exists, err := s.repo.EmailExists(req.Email)

	if err != nil {

		log.Println("❌ EMAIL CHECK ERROR:", err)

		return errors.New("failed to check email")
	}

	// Haddii email-ku horey database ugu jiro,
	// user cusub lama abuuri karo.
	if exists {
		return errors.New("email already exists")
	}

	// HASH PASSWORD
	// Password-ka plain text ahaan database laguma kaydinayo.
	// HashPassword wuxuu password-ka u beddelayaa
	// password hash ammaan ah.

	passwordHash, err := utils.HashPassword(req.Password)

	if err != nil {

		log.Println("❌ HASH PASSWORD ERROR:", err)

		return errors.New("failed to hash password")
	}

	// CREATE USER
	// User-ka waxaa lagu kaydinayaa database-ka.
	// req:
	// Xogta user-ka.
	// passwordHash:
	// Password-kii la hash-gareeyay.

	if err := s.repo.CreateUser(
		req,
		passwordHash,
	); err != nil {

		log.Println("❌ CREATE USER ERROR:", err)

		return errors.New("failed to create user")
	}

	// Haddii wax walba successful yihiin,
	// log ayaa la qorayaa.
	log.Println("✅ USER REGISTERED:", req.Email)

	// nil = wax error ah ma jiro.
	return nil
}



func (s *authService) Login(
	req models.LoginRequest,
) error {

	// CLEAN EMAIL

	req.Email = strings.TrimSpace(
		strings.ToLower(req.Email),
	)

	

	if req.Password == "" {
		return errors.New("password is required")
	}

	// Email waa inuu jiraa.
	if req.Email == "" {
		return errors.New("email is required")
	}

	// LOGIN LOG
	log.Println("========================================")
	log.Println("🔐 LOGIN START")
	log.Println("📧 EMAIL:", req.Email)

	
	userID, passwordHash, role, err :=
		s.repo.GetUserByEmail(req.Email)

	// Haddii user-ka la waayo ama database error dhaco,
	// waxaa loo celinayaa invalid credentials.
	if err != nil {

		log.Println("❌ GET USER ERROR:", err)

		return errors.New("invalid credentials")
	}

	log.Println("✅ USER FOUND")
	log.Println("👤 USER ID:", userID)
	log.Println("👤 ROLE:", role)

	// CHECK PASSWORD
	// Password-ka user-ka soo diray ayaa lala
	// barbar dhigayaa passwordHash-ka database-ka.
	// CheckPassword wuxuu sameynayaa comparison-ka.

	log.Println("🔐 CHECKING PASSWORD...")

	passwordOK := utils.CheckPassword(passwordHash,req.Password,)

	// Haddii password-ku khaldan yahay.
	if !passwordOK {

		log.Println("❌ PASSWORD INCORRECT")

		return errors.New("invalid credentials")
	}

	log.Println("✅ PASSWORD CORRECT")

	// GENERATE OTP
	// OTP cusub ayaa la generate-gareynayaa.
	// OTP = One-Time Password.

	otp := utils.GenerateOTP()

	// OTP-ga wuxuu shaqeynayaa 10 daqiiqo.
	expiresAt := time.Now().Add(
		10 * time.Minute,
	)

	log.Println("🔢 OTP GENERATED")
	log.Println("⏰ OTP EXPIRES:", expiresAt)


	if err := s.repo.DeleteOTP(req.Email); err != nil {

		log.Println("⚠️ OLD OTP DELETE ERROR:", err)

		// Continue; old OTP should not prevent login.
	}


	log.Println("💾 SAVING OTP...")

	if err := s.repo.CreateOTP(
		req.Email,
		userID,
		otp,
		expiresAt,
	); err != nil {

		log.Println("❌ SAVE OTP ERROR:", err)

		return errors.New(
			"failed to save otp",
		)
	}

	log.Println("✅ OTP SAVED")

	// SEND OTP EMAIL
	// OTP-ga waxaa email loogu dirayaa user-ka.

	log.Println("📧 SENDING OTP EMAIL...")

	if err := utils.SendOTPEmail(
		req.Email,
		otp,
	); err != nil {

		log.Println("❌ SEND OTP ERROR:", err)

		return errors.New(
			"otp email not sent",
		)
	}

	log.Println("✅ OTP EMAIL SENT")
	log.Println("🎉 LOGIN SUCCESS")
	log.Println("========================================")

	return nil
}

// VERIFY OTP
// VerifyOTP wuxuu xaqiijinayaa OTP-ga user-ka.
// Flow:
//
// User
//   ↓
// Email + OTP
//   ↓
// Get OTP
//   ↓
// Check Expiry
//   ↓
// Compare OTP
//   ↓
// Get User
//   ↓
// Generate Access Token
//   ↓
// Generate Refresh Token
//   ↓
// Delete OTP
//   ↓
// LoginResponse

func (s *authService) VerifyOTP(
	req models.VerifyOTPRequest,
) (*models.LoginResponse, error) {

	// CLEAN INPUT
	req.Email = strings.TrimSpace(
		strings.ToLower(req.Email),
	)

	req.OTP = strings.TrimSpace(req.OTP)

	// Email validation.
	if req.Email == "" {
		return nil, errors.New(
			"email is required",
		)
	}

	// OTP validation.
	if req.OTP == "" {
		return nil, errors.New(
			"otp is required",
		)
	}

	// GET OTP
	// Database-ka waxaa laga soo helayaa OTP-ga ugu dambeeyay
	// iyo waqtiga uu dhacayo.

	dbOTP, expiresAt, err :=
		s.repo.GetLatestOTP(req.Email)

	if err != nil {

		log.Println("❌ GET OTP ERROR:", err)

		return nil, errors.New(
			"otp not found",
		)
	}
	// CHECK EXPIRY
	// Haddii waqtiga hadda uu ka dambeeyo expiresAt,
	// OTP-ga wuu dhacay.

	if time.Now().After(expiresAt) {

		// OTP-ga dhacay waa la tirtirayaa.
		_ = s.repo.DeleteOTP(req.Email)

		return nil, errors.New(
			"otp expired",
		)
	}

	// CHECK OTP
	// OTP-ga user-ku soo diray ayaa lala barbar dhigaya
	// OTP-ga database-ka yaalla.

	if dbOTP != req.OTP {

		return nil, errors.New(
			"invalid otp",
		)
	}
	// GET USER
	// Marka OTP sax noqdo,
	// user ID iyo role ayaa database-ka laga soo qaadanayaa.

	userID, role, err :=
		s.repo.GetUserIDAndRole(req.Email)

	if err != nil {

		return nil, errors.New(
			"user not found",
		)
	}

	// ACCESS TOKEN
	// Access Token ayaa loo sameynayaa user-ka.
	// Waxaa lagu dhex kaydinayaa:
	// userID
	// role
	//
	// Access Token waxaa loo isticmaalaa
	// authentication-ka requests-ka dambe.

	accessToken, err :=
		utils.GenerateAccessToken(
			userID,
			role,
		)

	if err != nil {

		return nil, errors.New(
			"failed to generate access token",
		)
	}

	// REFRESH TOKEN
	// Refresh Token ayaa sidoo kale loo sameynayaa user-ka.
	// Waxaa loo isticmaali karaa in Access Token cusub
	// lagu sameeyo marka uu Access Token-ka dhaco.

	refreshToken, err :=
		utils.GenerateRefreshToken(userID)

	if err != nil {

		return nil, errors.New(
			"failed to generate refresh token",
		)
	}

	// DELETE OTP
	// OTP waa one-time password.
	// Marka la isticmaalo waa in laga tirtiraa database-ka,
	// si mar labaad aan loo isticmaali karin.

	if err := s.repo.DeleteOTP(
		req.Email,
	); err != nil {

		return nil, errors.New(
			"failed to delete otp",
		)
	}
	// RESPONSE
	// Access Token iyo Refresh Token ayaa loo celinayaa
	// Handler-ka.
	// Handler-ka ayaa markaas Client-ka ugu diri doona JSON.

	return &models.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// REFRESH TOKEN
// Refresh wuxuu sameeyaa Access Token cusub
// Flow:
// Refresh Token
//      ↓
// Validate Refresh Token
//      ↓
// Get User
//      ↓
// Get Role
//      ↓
// Generate New Access Token
//      ↓
// Return Access Token

func (s *authService) Refresh(
	refreshToken string,
) (string, error) {

	// Spaces-ka bilowga iyo dhammaadka waa la saarayaa.
	refreshToken = strings.TrimSpace(
		refreshToken,
	)

	// Refresh Token waa inuu jiraa.
	if refreshToken == "" {

		return "", errors.New(
			"refresh token is required",
		)
	}

	// VALIDATE REFRESH TOKEN
	// Token-ka waxaa lagu hubinayaa inuu sax yahay
	// iyo inuu weli valid yahay.

	userID, err :=
		utils.ValidateRefreshToken(refreshToken)

	if err != nil {

		return "", errors.New(
			"invalid refresh token",
		)
	}
	// GET USER
	// User ID-ga token-ka laga helay ayaa database-ka
	// lagu raadinayaa.
	// Waxaa laga soo qaadanayaa role-ka user-ka.

	_, _, role, err :=
		s.repo.GetUserByID(userID)

	if err != nil {

		return "", errors.New(
			"user not found",
		)
	}

	// GENERATE NEW ACCESS TOKEN
	// Access Token cusub ayaa la sameynayaa.

	accessToken, err :=
		utils.GenerateAccessToken(
			userID,
			role,
		)

	if err != nil {

		return "", errors.New(
			"failed to generate access token",
		)
	}

	// Access Token-ka cusub ayaa la celinayaa.
	return accessToken, nil
}

// LOGOUT
// Logout wuxuu user-ka ka saaraa session-ka isagoo
// token-ka gelinaya blacklist.
// Flow:
//
// Client
//   ↓
// Logout Token
//   ↓
// Validate token exists
//   ↓
// BlacklistToken
//   ↓
// Logout success

func (s *authService) Logout(
	token string,
) error {

	// Spaces-ka token-ka laga saarayaa.
	token = strings.TrimSpace(token)

	// Token waa inuu jiraa.
	if token == "" {

		return errors.New(
			"token is required",
		)
	}
	// BLACKLIST TOKEN
	// Markaas system-ku wuxuu ogaan karaa in token-kan
	// logout loo sameeyay.

	if err := s.repo.BlacklistToken(
		token,
	); err != nil {

		return errors.New(
			"failed to logout",
		)
	}

	// nil = logout successful.
	return nil
}

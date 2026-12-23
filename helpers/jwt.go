package utils

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// =====================================================
// JWT SECRET KEY
// =====================================================
//
// Waxaa fiican in secret-ka laga akhriyo .env
//
// JWT_SECRET=your-secret-key
//
// =====================================================

func getSecretKey() []byte {

	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		secret = "super-secret-key"
	}

	return []byte(secret)
}

// =====================================================
// GENERATE ACCESS TOKEN
// =====================================================
//
// Access Token:
// - User ID
// - Role
// - Expiration: 2 hours
//
// =====================================================

func GenerateAccessToken(
	userID int,
	role string,
) (string, error) {

	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(2 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(getSecretKey())
}

// =====================================================
// GENERATE REFRESH TOKEN
// =====================================================
//
// Refresh Token:
// - User ID
// - Expiration: 7 days
//
// =====================================================

func GenerateRefreshToken(
	userID int,
) (string, error) {

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(getSecretKey())
}

// =====================================================
// VALIDATE REFRESH TOKEN
// =====================================================

func ValidateRefreshToken(
	tokenStr string,
) (int, error) {

	token, err := jwt.Parse(
		tokenStr,
		func(token *jwt.Token) (interface{}, error) {

			// Check signing method
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New(
					"invalid signing method",
				)
			}

			return getSecretKey(), nil
		},
	)

	if err != nil {
		return 0, errors.New("invalid refresh token")
	}

	if !token.Valid {
		return 0, errors.New("invalid refresh token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	if !ok {
		return 0, errors.New("invalid token claims")
	}

	// =================================================
	// CHECK EXPIRATION
	// =================================================

	exp, ok := claims["exp"].(float64)

	if !ok {
		return 0, errors.New("invalid expiration")
	}

	if int64(exp) < time.Now().Unix() {
		return 0, errors.New("refresh token expired")
	}

	// =================================================
	// GET USER ID
	// =================================================

	userID, ok := claims["user_id"].(float64)

	if !ok {
		return 0, errors.New("invalid user id")
	}

	return int(userID), nil
}

// =====================================================
// VALIDATE ACCESS TOKEN
// =====================================================
//
// Returns:
// - userID
// - role
// - error
//
// =====================================================

func ValidateAccessToken(
	tokenStr string,
) (int, string, error) {

	token, err := jwt.Parse(
		tokenStr,
		func(token *jwt.Token) (interface{}, error) {

			// Check signing method
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New(
					"invalid signing method",
				)
			}

			return getSecretKey(), nil
		},
	)

	if err != nil {
		return 0, "", errors.New("invalid access token")
	}

	if !token.Valid {
		return 0, "", errors.New("invalid access token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	if !ok {
		return 0, "", errors.New(
			"invalid token claims",
		)
	}

	// =================================================
	// GET USER ID
	// =================================================

	userIDValue, ok := claims["user_id"]

	if !ok {
		return 0, "", errors.New(
			"user_id missing from token",
		)
	}

	var userID int

	switch value := userIDValue.(type) {

	case float64:
		userID = int(value)

	case int:
		userID = value

	case string:
		parsedID, err := strconv.Atoi(value)

		if err != nil {
			return 0, "", errors.New(
				"invalid user_id",
			)
		}

		userID = parsedID

	default:
		return 0, "", errors.New(
			"invalid user_id",
		)
	}

	if userID <= 0 {
		return 0, "", errors.New(
			"invalid user_id",
		)
	}

	// =================================================
	// GET ROLE
	// =================================================

	role, ok := claims["role"].(string)

	if !ok || role == "" {
		return 0, "", errors.New(
			"role missing from token",
		)
	}

	return userID, role, nil
}

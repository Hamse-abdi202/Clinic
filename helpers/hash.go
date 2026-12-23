package utils

import "golang.org/x/crypto/bcrypt"

// =====================================================
// HASH PASSWORD
// =====================================================
//
// HashPassword:
// - Password-ka plain text ayuu qaataa
// - bcrypt ayuu ku hash-gareeyaa
// - Hash-ka ayuu soo celiyaa
//
// =====================================================

func HashPassword(password string) (string, error) {

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// =====================================================
// CHECK PASSWORD
// =====================================================
//
// CheckPassword:
// - Hash-ka database-ka ayuu qaataa
// - Password-ka user-ka uu soo geliyay ayuu qaataa
// - Haddii ay isku mid yihiin → true
// - Haddii aysan isku mid ahayn → false
//
// =====================================================

func CheckPassword(hash, password string) bool {

	err := bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	)

	return err == nil
}

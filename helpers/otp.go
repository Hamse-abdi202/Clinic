package utils

import (
	"crypto/rand"
	"fmt"
)

// =====================================================
// GENERATE OTP
// =====================================================
//
// GenerateOTP:
// - Wuxuu sameeyaa 6-digit OTP
// - OTP-gu wuxuu noqon karaa 000000 ilaa 999999
// - crypto/rand ayaa loo isticmaalaa security fiican
//
// =====================================================

func GenerateOTP() string {

	var number uint32

	err := func() error {
		var b [4]byte

		_, err := rand.Read(b[:])
		if err != nil {
			return err
		}

		number = uint32(b[0])<<24 |
			uint32(b[1])<<16 |
			uint32(b[2])<<8 |
			uint32(b[3])

		return nil
	}()

	if err != nil {
		return ""
	}

	return fmt.Sprintf(
		"%06d",
		number%1000000,
	)
}

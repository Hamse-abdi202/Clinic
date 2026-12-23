package utils

import config "clinic-system/infra"

// =====================================================
// CHECK TOKEN BLACKLIST
// =====================================================
//
// IsTokenBlacklisted:
// - Database-ka ayuu ka hubiyaa token-ka
// - Haddii token-ku blacklist ku jiro → true
// - Haddii uusan ku jirin → false
// - Haddii database error dhaco → true
//   si token-ka loo diido.
//
// =====================================================

func IsTokenBlacklisted(token string) bool {

	var exists bool

	err := config.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM token_blacklist
			WHERE token = $1
		)
	`, token).Scan(&exists)

	if err != nil {
		return true
	}

	return exists
}

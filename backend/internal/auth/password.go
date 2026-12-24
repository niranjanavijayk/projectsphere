package auth // Part of the "auth" package

// Imports
import "golang.org/x/crypto/bcrypt"

// Store only a bcrypt hash, never the password
func HashPassword(password string) (string, error) {
	// Call generate from password, get hash
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	// Stop if something failed
	if err != nil {
		// Return the result
		return "", err
	}

	// Return the result
	return string(hash), nil
}

// Compare a typed password with the stored hash
func CheckPassword(password, hash string) error {
	// Return the result
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

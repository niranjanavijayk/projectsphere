package auth // Login security lives here

// Imports
import (
	"errors"
	"time"

	// Imports
	"github.com/golang-jwt/jwt/v5"

	// Imports
	entuser "projectsphere/ent/user"
)

// Error for a bad token
var ErrInvalidToken = errors.New("invalid token")

// Data inside the token
type Claims struct {
	// Standard fields such as expiry
	jwt.RegisteredClaims
	UserID   int          `json:"user_id"`             // Who
	Role     entuser.Role `json:"role"`                // What they may do
	TenantID *int         `json:"tenant_id,omitempty"` // Which organization (empty for Super Admin)
}

// Creates the JWT: user id, role, organization id, expiry
func NewToken(secret string, userID int, role entuser.Role, tenantID *int, lifetime time.Duration) (string, error) {
	// Current time
	now := time.Now()

	// Fill the data
	claims := Claims{
		// Standard fields
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),               // Created at
			ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)), // Expires at
		},
		UserID:   userID,   // User id
		Role:     role,     // Role
		TenantID: tenantID, // Organization id
	}

	// Sign with the secret using HS256
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// Verifies a JWT and returns its data
func ParseToken(secret, raw string) (*Claims, error) {
	// Decode and verify
	token, err := jwt.ParseWithClaims(raw, &Claims{}, func(parsed *jwt.Token) (interface{}, error) {
		// Not the expected signing method?
		if parsed.Method != jwt.SigningMethodHS256 {
			// Reject
			return nil, ErrInvalidToken
		}

		// The secret used to check the signature
		return []byte(secret), nil
	})

	// Bad signature or expired?
	if err != nil {
		// Reject
		return nil, ErrInvalidToken
	}

	// Read the data
	claims, ok := token.Claims.(*Claims)

	// Stop if not valid
	if !ok || !token.Valid {
		// Reject
		return nil, ErrInvalidToken
	}

	// Token is good
	return claims, nil
}

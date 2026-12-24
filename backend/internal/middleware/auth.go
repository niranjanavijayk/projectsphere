package middleware // Part of the "middleware" package

// Imports
import (
	"net/http"
	"strings"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/ent"
	enttenant "projectsphere/ent/tenant"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
)

type contextKey string

const claimsKey contextKey = "auth_claims"

// Auth
func Auth(jwtSecret string, client *ent.Client) gin.HandlerFunc {
	// Return the result
	return func(c *gin.Context) {
		// 1. Read "Authorization: Bearer <token>"
		header := c.GetHeader("Authorization")

		// Parts comes from split n
		parts := strings.SplitN(header, " ", 2)

		// Check the condition
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "authentication required"})

			// Stop here
			return
		}

		// 2. Check the token signature and expiry
		claims, err := auth.ParseToken(jwtSecret, parts[1])

		// Stop if something failed
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "invalid or expired token"})

			// Stop here
			return
		}

		// 3. The user must exist and be active
		user, err := client.User.Get(c.Request.Context(), claims.UserID)

		// Stop if something failed
		if err != nil || !user.IsActive {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "account is inactive"})

			// Stop here
			return
		}
		// 4. Their organization must be active
		if user.TenantID != nil {
			// Call get, get tenant
			tenant, err := client.Tenant.Get(c.Request.Context(), *user.TenantID)

			// Stop if something failed
			if err != nil || tenant.Status != enttenant.StatusActive {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "tenant is inactive"})

				// Stop here
				return
			}
		}

		// 5. Save user details for the next handlers
		c.Set(string(claimsKey), claims)
		c.Next()
	}
}

// Allow only the listed roles, otherwise 403
func RequireRole(roles ...entuser.Role) gin.HandlerFunc {
	// Allowed comes from make
	allowed := make(map[entuser.Role]bool, len(roles))

	// Repeat for each of roles
	for _, role := range roles {
		// Set allowed
		allowed[role] = true
	}

	// Return the result
	return func(c *gin.Context) {
		claims, ok := Claims(c)

		// Stop if not valid
		if !ok || !allowed[claims.Role] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": "FORBIDDEN", "message": "insufficient role"})

			// Stop here
			return
		}
		c.Next()
	}
}

// Claims
func Claims(c *gin.Context) (*auth.Claims, bool) {
	value, exists := c.Get(string(claimsKey))

	// Check the condition
	if !exists {
		// Return the result
		return nil, false
	}
	claims, ok := value.(*auth.Claims)

	// Return the result
	return claims, ok
}

// Tenant ID
func TenantID(c *gin.Context) (int, bool) {
	claims, ok := Claims(c)

	// Stop if not valid
	if !ok || claims.TenantID == nil {
		// Return the result
		return 0, false
	}

	// Return the result
	return *claims.TenantID, true
}

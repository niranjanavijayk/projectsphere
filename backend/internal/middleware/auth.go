package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"projectsphere/ent"
	enttenant "projectsphere/ent/tenant"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
)

type contextKey string

const claimsKey contextKey = "auth_claims"

func Auth(jwtSecret string, client *ent.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "authentication required"})
			return
		}

		claims, err := auth.ParseToken(jwtSecret, parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "invalid or expired token"})
			return
		}

		user, err := client.User.Get(c.Request.Context(), claims.UserID)
		if err != nil || !user.IsActive {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "account is inactive"})
			return
		}
		if user.TenantID != nil {
			tenant, err := client.Tenant.Get(c.Request.Context(), *user.TenantID)
			if err != nil || tenant.Status != enttenant.StatusActive {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "tenant is inactive"})
				return
			}
		}

		c.Set(string(claimsKey), claims)
		c.Next()
	}
}

func RequireRole(roles ...entuser.Role) gin.HandlerFunc {
	allowed := make(map[entuser.Role]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}
	return func(c *gin.Context) {
		claims, ok := Claims(c)
		if !ok || !allowed[claims.Role] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": "FORBIDDEN", "message": "insufficient role"})
			return
		}
		c.Next()
	}
}

func Claims(c *gin.Context) (*auth.Claims, bool) {
	value, exists := c.Get(string(claimsKey))
	if !exists {
		return nil, false
	}
	claims, ok := value.(*auth.Claims)
	return claims, ok
}

func TenantID(c *gin.Context) (int, bool) {
	claims, ok := Claims(c)
	if !ok || claims.TenantID == nil {
		return 0, false
	}
	return *claims.TenantID, true
}

package middleware

import (
	"net/http"
	"strings"

	"transport_card_api/jwtauth"

	"github.com/gin-gonic/gin"
)

const claimsContextKey = "jwt_claims"

// JWTMiddleware проверяет заголовок Authorization: Bearer <token>.
func JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid authorization header"})
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(h, "Bearer"))
		claims, err := jwtauth.ParseToken(raw)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

// ClaimsFromContext возвращает claims после JWTMiddleware.
func ClaimsFromContext(c *gin.Context) (*jwtauth.Claims, bool) {
	v, ok := c.Get(claimsContextKey)
	if !ok {
		return nil, false
	}
	cl, ok := v.(*jwtauth.Claims)
	return cl, ok
}

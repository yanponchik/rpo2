package middleware

import (
	"net/http"

	"transport_card_api/jwtauth"

	"github.com/gin-gonic/gin"
)

func claimsOrAbort(c *gin.Context) (*jwtauth.Claims, bool) {
	cl, ok := ClaimsFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return nil, false
	}
	return cl, true
}

// RequireAdmin требует JWT с is_admin; иначе 401/403.
func RequireAdmin(c *gin.Context) bool {
	cl, ok := claimsOrAbort(c)
	if !ok {
		return false
	}
	if !cl.IsAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin only"})
		return false
	}
	return true
}

// RequireSelfOrAdmin разрешает доступ к ресурсу пользователя targetUserID только самому пользователю или админу.
func RequireSelfOrAdmin(c *gin.Context, targetUserID int) (*jwtauth.Claims, bool) {
	cl, ok := claimsOrAbort(c)
	if !ok {
		return nil, false
	}
	if cl.IsAdmin || cl.UserID == targetUserID {
		return cl, true
	}
	c.JSON(http.StatusForbidden, gin.H{"error": "cannot access other users"})
	return nil, false
}

package middleware

import (
	"net/http"

	"transport_card_api/jwtauth"

	"github.com/gin-gonic/gin"
)

func claimsOrAbort(c *gin.Context) (*jwtauth.Claims, bool) {
	cl, ok := ClaimsFromContext(c) // получает claims из контекста
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
		return nil, false
	}
	return cl, true
}

// RequireAdmin требует JWT с is_admin; иначе 401/403.
func RequireAdmin(c *gin.Context) bool {
	cl, ok := claimsOrAbort(c) // получает claims из контекста
	if !ok {
		return false
	}
	if !cl.IsAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "администратор только"})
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
	c.JSON(http.StatusForbidden, gin.H{"error": "нельзя получить доступ к другим пользователям"})
	return nil, false
}

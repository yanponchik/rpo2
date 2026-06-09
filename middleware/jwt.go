package middleware

import (
	"net/http"
	"strings"

	"transport_card_api/jwtauth"

	"github.com/gin-gonic/gin"
)

const claimsContextKey = "jwt_claims"

// JWTMiddleware проверяет заголовок Authorization.
// Поддерживает форматы:
// - "Bearer <token>"
// - "<token>" (без префикса Bearer)
func JWTMiddleware() gin.HandlerFunc { //возвращает функцию-обработчик для Gin
	return func(c *gin.Context) { //функция-обработчик для Gin
		h := c.GetHeader("Authorization") // получает заголовок Authorization из http запроса
		if h == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "пустой или невалидный заголовок Authorization"})
			return
		}
		raw := strings.TrimSpace(h)
		if strings.HasPrefix(raw, "Bearer ") {
			raw = strings.TrimSpace(strings.TrimPrefix(raw, "Bearer"))
		}
		claims, err := jwtauth.ParseToken(raw) // парсит токен и возвращает claims и ошибку
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "невалидный или просроченный токен"})
			return
		}
		c.Set(claimsContextKey, claims) // устанавливает claims в контекст
		c.Next() // передает управление следующему обработчику
	}
}

// ClaimsFromContext возвращает claims после JWTMiddleware.
func ClaimsFromContext(c *gin.Context) (*jwtauth.Claims, bool) { //возвращает claims из контекста
	v, ok := c.Get(claimsContextKey) // получает claims из контекста
	if !ok { 
		return nil, false 
	}
	cl, ok := v.(*jwtauth.Claims) // приведение типа v к типу *jwtauth.Claims
	return cl, ok // возвращает claims и true если claims найден
}

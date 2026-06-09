package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ParseID читает :id из пути; при ошибке отвечает 400 и возвращает false.
func ParseID(c *gin.Context) (int, bool) { 
	s := c.Param("id") // получает :id из пути
	id, err := strconv.Atoi(s) // преобразует строку в int
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "невалидный id"})
		return 0, false
	}
	return id, true
}

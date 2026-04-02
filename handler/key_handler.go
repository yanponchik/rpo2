package handler

import (
	"database/sql"
	"net/http"

	"transport_card_api/middleware"
	"transport_card_api/models"
	"transport_card_api/service"

	"github.com/gin-gonic/gin"
)

type KeyHandler struct {
	svc *service.KeyService
}

func NewKeyHandler(svc *service.KeyService) *KeyHandler {
	return &KeyHandler{svc: svc}
}

// GetAllKeys godoc
// @Summary      Список всех ключей (загрузка на терминал)
// @Security     BearerAuth
// @Tags         keys
// @Produce      json
// @Success      200  {array}   models.Key
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /keys [get]
func (h *KeyHandler) GetAllKeys(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	keys, err := h.svc.GetAllKeys()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, keys)
}

// CreateKey godoc
// @Summary      Создать ключ
// @Security     BearerAuth
// @Tags         keys
// @Accept       json
// @Produce      json
// @Param        body  body      models.Key  true  "Ключ"
// @Success      201   {object}  models.Key
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /keys [post]
func (h *KeyHandler) CreateKey(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	var k models.Key
	if err := c.ShouldBindJSON(&k); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	k.ID = 0
	if err := h.svc.CreateKey(&k); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, k)
}

// GetKeyByID godoc
// @Summary      Получить ключ по id
// @Security     BearerAuth
// @Tags         keys
// @Produce      json
// @Param        id   path      int  true  "Key ID"
// @Success      200  {object}  models.Key
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /keys/{id} [get]
func (h *KeyHandler) GetKeyByID(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	k, err := h.svc.GetKeyByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, k)
}

// UpdateKey godoc
// @Summary      Обновить ключ
// @Security     BearerAuth
// @Tags         keys
// @Accept       json
// @Produce      json
// @Param        id    path      int         true  "Key ID"
// @Param        body  body      models.Key  true  "Данные"
// @Success      200   {object}  models.Key
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /keys/{id} [put]
func (h *KeyHandler) UpdateKey(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	var k models.Key
	if err := c.ShouldBindJSON(&k); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	k.ID = id
	if err := h.svc.UpdateKey(&k); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, k)
}

// DeleteKey godoc
// @Summary      Удалить ключ
// @Security     BearerAuth
// @Tags         keys
// @Produce      json
// @Param        id   path  int  true  "Key ID"
// @Success      204  "No Content"
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /keys/{id} [delete]
func (h *KeyHandler) DeleteKey(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteKey(id); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

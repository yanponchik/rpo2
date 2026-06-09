package handler

import (
	"database/sql"
	"net/http"

	"transport_card_api/middleware"
	"transport_card_api/models"
	"transport_card_api/service"

	"github.com/gin-gonic/gin"
)

type TerminalHandler struct {
	svc *service.TerminalService
}

func NewTerminalHandler(svc *service.TerminalService) *TerminalHandler {
	return &TerminalHandler{svc: svc}
}

// GetAllTerminals godoc
// @Summary      Список всех терминалов
// @Security     BearerAuth
// @Tags         terminals
// @Produce      json
// @Success      200  {array}   models.Terminal
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /terminals [get]
func (h *TerminalHandler) GetAllTerminals(c *gin.Context) {
	list, err := h.svc.ListAllTerminals()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// CreateTerminal godoc
// @Summary      Создать терминал
// @Security     BearerAuth
// @Tags         terminals
// @Accept       json
// @Produce      json
// @Param        body  body      models.Terminal  true  "Терминал"
// @Success      201   {object}  models.Terminal
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /terminals [post]
func (h *TerminalHandler) CreateTerminal(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	var t models.Terminal
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	t.ID = 0
	if err := h.svc.CreateTerminal(&t); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, t)
}

// GetTerminalByID godoc
// @Summary      Получить терминал по id
// @Security     BearerAuth
// @Tags         terminals
// @Produce      json
// @Param        id   path      int  true  "Terminal ID"
// @Success      200  {object}  models.Terminal
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /terminals/{id} [get]
func (h *TerminalHandler) GetTerminalByID(c *gin.Context) {
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	t, err := h.svc.GetTerminalByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

// UpdateTerminal godoc
// @Summary      Обновить терминал
// @Security     BearerAuth
// @Tags         terminals
// @Accept       json
// @Produce      json
// @Param        id    path      int              true  "Terminal ID"
// @Param        body  body      models.Terminal  true  "Данные"
// @Success      200   {object}  models.Terminal
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /terminals/{id} [put]
func (h *TerminalHandler) UpdateTerminal(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	var t models.Terminal
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	t.ID = id
	if err := h.svc.UpdateTerminal(&t); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

// DeleteTerminal godoc
// @Summary      Удалить терминал
// @Security     BearerAuth
// @Tags         terminals
// @Produce      json
// @Param        id   path  int  true  "Terminal ID"
// @Success      204  "No Content"
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /terminals/{id} [delete]
func (h *TerminalHandler) DeleteTerminal(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteTerminal(id); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

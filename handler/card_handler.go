package handler

import (
	"database/sql"
	"net/http"

	"transport_card_api/middleware"
	"transport_card_api/models"
	"transport_card_api/service"

	"github.com/gin-gonic/gin"
)

type CardHandler struct {
	svc *service.CardService
}

func NewCardHandler(svc *service.CardService) *CardHandler {
	return &CardHandler{svc: svc}
}

// GetAllCards godoc
// @Summary      Список карт (участник — только свои)
// @Security     BearerAuth
// @Tags         cards
// @Produce      json
// @Success      200  {array}   models.Card
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /cards [get]
func (h *CardHandler) GetAllCards(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	var list []models.Card
	var err error
	if cl.IsAdmin {
		list, err = h.svc.ListAllCards()
	} else {
		list, err = h.svc.ListCardsByUserID(cl.UserID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// CreateCard godoc
// @Summary      Создать карту (владелец user_id — только админ; участнику карта привязывается к нему)
// @Security     BearerAuth
// @Tags         cards
// @Accept       json
// @Produce      json
// @Param        body  body      models.Card  true  "Карта (id не указывать)"
// @Success      201   {object}  models.Card
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /cards [post]
func (h *CardHandler) CreateCard(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	var card models.Card
	if err := c.ShouldBindJSON(&card); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	card.ID = 0
	if !cl.IsAdmin {
		card.User_id = cl.UserID
	}
	if err := h.svc.CreateCard(&card); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, card)
}

// GetCardByID godoc
// @Summary      Получить карту по id
// @Security     BearerAuth
// @Tags         cards
// @Produce      json
// @Param        id   path      int  true  "Card ID"
// @Success      200  {object}  models.Card
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /cards/{id} [get]
func (h *CardHandler) GetCardByID(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	card, err := h.svc.GetCardByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	if !cl.IsAdmin {
		own, err := h.svc.CardBelongsToUser(id, cl.UserID)
		if err != nil || !own {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "нет доступа к этой карте"})
			return
		}
	}
	c.JSON(http.StatusOK, card)
}

// UpdateCard godoc
// @Summary      Обновить карту
// @Security     BearerAuth
// @Tags         cards
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "Card ID"
// @Param        body  body      models.Card  true  "Поля карты"
// @Success      200   {object}  models.Card
// @Failure      400   {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /cards/{id} [put]
func (h *CardHandler) UpdateCard(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	var card models.Card
	if err := c.ShouldBindJSON(&card); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	card.ID = id
	if !cl.IsAdmin {
		own, err := h.svc.CardBelongsToUser(id, cl.UserID)
		if err != nil || !own {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "нет доступа к этой карте"})
			return
		}
		prev, err := h.svc.GetCardByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}
		card.User_id = prev.User_id
	}
	if err := h.svc.UpdateCard(&card); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, card)
}

// UpdateCardBalance godoc
// @Summary      Обновить баланс карты
// @Security     BearerAuth
// @Tags         cards
// @Accept       json
// @Produce      json
// @Param        id    path      int                   true  "Card ID"
// @Param        body  body      UpdateBalanceRequest  true  "Новый баланс"
// @Success      204   "No Content"
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /cards/{id}/balance [put]
func (h *CardHandler) UpdateCardBalance(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if !cl.IsAdmin {
		own, err := h.svc.CardBelongsToUser(id, cl.UserID)
		if err != nil || !own {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "нет доступа к этой карте"})
			return
		}
	}
	var req UpdateBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	if err := h.svc.UpdateBalance(id, req.Balance); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// DeleteCard godoc
// @Summary      Удалить карту
// @Security     BearerAuth
// @Tags         cards
// @Produce      json
// @Param        id   path  int  true  "Card ID"
// @Success      204  "No Content"
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /cards/{id} [delete]
func (h *CardHandler) DeleteCard(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if !cl.IsAdmin {
		c.JSON(http.StatusForbidden, ErrorResponse{Error: "удалять карты может только администратор"})
		return
	}
	if err := h.svc.DeleteCard(id); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

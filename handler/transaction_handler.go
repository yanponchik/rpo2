package handler

import (
	"database/sql"
	"net/http"
	"strings"

	"transport_card_api/jwtauth"
	"transport_card_api/middleware"
	"transport_card_api/models"
	"transport_card_api/service"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	svc *service.TransactionService
}

func NewTransactionHandler(svc *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{svc: svc}
}

// resolvedCardID из card_number (приоритет) или card_id; для участника — только своя карта.
func (h *TransactionHandler) resolvedCardID(c *gin.Context, cl *jwtauth.Claims, cardID int, cardNumber string) (int, bool) {
	num := strings.TrimSpace(cardNumber)
	var resolved int
	if num != "" {
		id, err := h.svc.CardIDByNumber(num)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusBadRequest, ErrorResponse{Error: "карта с таким номером не найдена"})
				return 0, false
			}
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return 0, false
		}
		if cardID > 0 && cardID != id {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "card_id не совпадает с номером карты"})
			return 0, false
		}
		resolved = id
	} else {
		if cardID <= 0 {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "укажите card_id или card_number"})
			return 0, false
		}
		resolved = cardID
	}
	if !cl.IsAdmin {
		own, err := h.svc.CardBelongsToUser(resolved, cl.UserID)
		if err != nil || !own {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "можно указывать только свою карту"})
			return 0, false
		}
	}
	return resolved, true
}

// GetAllTransactions godoc
// @Summary      Список транзакций (участник — только по своим картам)
// @Security     BearerAuth
// @Tags         transactions
// @Produce      json
// @Success      200  {array}   models.Transaction
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /transactions [get]
func (h *TransactionHandler) GetAllTransactions(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	var list []models.Transaction
	var err error
	if cl.IsAdmin {
		list, err = h.svc.ListAllTransactions()
	} else {
		list, err = h.svc.ListTransactionsForUser(cl.UserID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// CreateTransaction godoc
// @Summary      Создать транзакцию (card_number или card_id; участник — только своя карта)
// @Security     BearerAuth
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        body  body      TransactionWriteRequest  true  "Транзакция"
// @Success      201   {object}  models.Transaction
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	var req TransactionWriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "укажите сумму (не 0), id терминала (от 1) и карту"})
		return
	}
	if req.Amount == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "сумма операции не может быть 0"})
		return
	}
	if req.Terminal_id <= 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "укажите id терминала (от 1)"})
		return
	}
	cardID, ok := h.resolvedCardID(c, cl, req.Card_id, req.Card_number)
	if !ok {
		return
	}
	t := models.Transaction{
		Amount:      req.Amount,
		Card_id:     cardID,
		Terminal_id: req.Terminal_id,
	}
	if err := h.svc.CreateTransaction(&t); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, t)
}

// GetTransactionByID godoc
// @Summary      Получить транзакцию по id
// @Security     BearerAuth
// @Tags         transactions
// @Produce      json
// @Param        id   path      int  true  "Transaction ID"
// @Success      200  {object}  models.Transaction
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /transactions/{id} [get]
func (h *TransactionHandler) GetTransactionByID(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	t, err := h.svc.GetTransactionByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	if !cl.IsAdmin {
		vis, err := h.svc.TransactionVisibleToUser(id, cl.UserID)
		if err != nil || !vis {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "нет доступа"})
			return
		}
	}
	c.JSON(http.StatusOK, t)
}

// UpdateTransaction godoc
// @Summary      Обновить транзакцию
// @Security     BearerAuth
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        id    path      int                       true  "Transaction ID"
// @Param        body  body      TransactionWriteRequest   true  "Данные"
// @Success      200   {object}  models.Transaction
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Router       /transactions/{id} [put]
func (h *TransactionHandler) UpdateTransaction(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if !cl.IsAdmin {
		vis, err := h.svc.TransactionVisibleToUser(id, cl.UserID)
		if err != nil || !vis {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "нет доступа"})
			return
		}
	}
	var req TransactionWriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	cardID, ok := h.resolvedCardID(c, cl, req.Card_id, req.Card_number)
	if !ok {
		return
	}
	existing, err := h.svc.GetTransactionByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	t := models.Transaction{
		ID:          id,
		Amount:      req.Amount,
		Card_id:     cardID,
		Terminal_id: req.Terminal_id,
		Created_at:  existing.Created_at,
	}
	if err := h.svc.UpdateTransaction(&t); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

// DeleteTransaction godoc
// @Summary      Удалить транзакцию
// @Security     BearerAuth
// @Tags         transactions
// @Produce      json
// @Param        id   path  int  true  "Transaction ID"
// @Success      204  "No Content"
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Router       /transactions/{id} [delete]
func (h *TransactionHandler) DeleteTransaction(c *gin.Context) {
	cl, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if !cl.IsAdmin {
		vis, err := h.svc.TransactionVisibleToUser(id, cl.UserID)
		if err != nil || !vis {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "нет доступа"})
			return
		}
	}
	if err := h.svc.DeleteTransaction(id); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

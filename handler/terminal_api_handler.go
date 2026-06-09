package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"transport_card_api/middleware"
	"transport_card_api/service"

	"github.com/gin-gonic/gin"
)

const maxCardBalance = 2147483647

// TerminalAPIHandler методы для терминалов (загрузка ключей, авторизация платежа).
type TerminalAPIHandler struct {
	keys *service.KeyService
	tx   *service.TransactionService
}

func NewTerminalAPIHandler(keys *service.KeyService, tx *service.TransactionService) *TerminalAPIHandler {
	return &TerminalAPIHandler{keys: keys, tx: tx}
}

// GetAllKeys godoc
// @Summary      Список всех ключей (загрузка на терминал)
// @Security     BearerAuth
// @Tags         terminal_api
// @Produce      json
// @Success      200  {array}   models.Key
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /terminal-api/keys [get]
func (h *TerminalAPIHandler) GetAllKeys(c *gin.Context) {
	if _, ok := middleware.ClaimsFromContext(c); !ok {
		return
	}
	keys, err := h.keys.GetAllKeys()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, keys)
}

// AuthorizePayment godoc
// @Summary      Авторизация платежа по номеру карты и сумме
// @Security     BearerAuth
// @Tags         terminal_api
// @Accept       json
// @Produce      json
// @Param        body  body      AuthorizePaymentRequest  true  "Карта и сумма"
// @Success      200   {object}  AuthorizePaymentResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /terminal-api/authorize [post]
func (h *TerminalAPIHandler) AuthorizePayment(c *gin.Context) {
	var req AuthorizePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	ok, err := h.tx.AuthorizePayment(req.CardNumber, req.Amount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusOK, AuthorizePaymentResponse{Authorized: false, Message: "card not found"})
			return
		}
		c.JSON(http.StatusOK, AuthorizePaymentResponse{Authorized: false, Message: err.Error()})
		return
	}
	if !ok {
		c.JSON(http.StatusOK, AuthorizePaymentResponse{Authorized: false, Message: "declined"})
		return
	}
	c.JSON(http.StatusOK, AuthorizePaymentResponse{Authorized: true, Message: "approved"})
}

// CompleteOperation godoc
// @Summary      Завершение операции терминала после записи карты
// @Security     BearerAuth
// @Tags         terminal_api
// @Accept       json
// @Produce      json
// @Param        body  body      CompleteTerminalOperationRequest  true  "Результат операции"
// @Success      200   {object}  CompleteTerminalOperationResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /terminal-api/complete [post]
func (h *TerminalAPIHandler) CompleteOperation(c *gin.Context) {
	var req CompleteTerminalOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	if req.BalanceAfter < 0 || req.BalanceAfter > maxCardBalance {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "balance_after is out of card range (0..2147483647)"})
		return
	}
	tx, card, err := h.tx.CompleteTerminalOperation(
		req.CardNumber,
		req.Amount,
		req.BalanceAfter,
		req.TerminalID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "card not found"})
			return
		}
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, CompleteTerminalOperationResponse{
		Message:     "completed",
		Card:        *card,
		Transaction: *tx,
	})
}

package handler

import (
	"database/sql"
	"errors"
	"net/http"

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

// GetAllTransactions godoc
// @Summary      Список всех транзакций
// @Security     BearerAuth
// @Tags         transactions
// @Produce      json
// @Success      200  {array}   models.Transaction
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /transactions [get]
func (h *TransactionHandler) GetAllTransactions(c *gin.Context) {
	list, err := h.svc.ListAllTransactions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// AuthorizePayment godoc
// @Summary      Авторизация платежа по номеру карты и сумме
// @Security     BearerAuth
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        body  body      AuthorizePaymentRequest  true  "Карта и сумма"
// @Success      200   {object}  AuthorizePaymentResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /transactions/authorize [post]
func (h *TransactionHandler) AuthorizePayment(c *gin.Context) {
	var req AuthorizePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	ok, err := h.svc.AuthorizePayment(req.CardNumber, req.Amount)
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

// CreateTransaction godoc
// @Summary      Создать транзакцию
// @Security     BearerAuth
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        body  body      models.Transaction  true  "Транзакция"
// @Success      201   {object}  models.Transaction
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var t models.Transaction
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	t.ID = 0
	if err := h.svc.CreateTransaction(&t); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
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
// @Failure      404  {object}  ErrorResponse
// @Router       /transactions/{id} [get]
func (h *TransactionHandler) GetTransactionByID(c *gin.Context) {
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
	c.JSON(http.StatusOK, t)
}

// UpdateTransaction godoc
// @Summary      Обновить транзакцию
// @Security     BearerAuth
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        id    path      int                  true  "Transaction ID"
// @Param        body  body      models.Transaction   true  "Данные"
// @Success      200   {object}  models.Transaction
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /transactions/{id} [put]
func (h *TransactionHandler) UpdateTransaction(c *gin.Context) {
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	var t models.Transaction
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	t.ID = id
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
// @Failure      500  {object}  ErrorResponse
// @Router       /transactions/{id} [delete]
func (h *TransactionHandler) DeleteTransaction(c *gin.Context) {
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteTransaction(id); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

package handler

import (
	"database/sql"
	"net/http"

	"transport_card_api/middleware"
	"transport_card_api/models"
	"transport_card_api/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetAllUsers godoc
// @Summary      Список всех пользователей
// @Security     BearerAuth
// @Tags         users
// @Produce      json
// @Success      200  {array}   models.User
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /users [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	list, err := h.svc.ListAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// CreateUser godoc
// @Summary      Создать пользователя
// @Security     BearerAuth
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body      UserCreateRequest  true  "Данные"
// @Success      201   {object}  models.User
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	var req UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	u := &models.User{Login: req.Login, Password: req.Password, IsAdmin: req.IsAdmin}
	if err := h.svc.CreateUser(u); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, u)
}

// GetUserByID godoc
// @Summary      Получить пользователя по id
// @Security     BearerAuth
// @Tags         users
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  models.User
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /users/{id} [get]
func (h *UserHandler) GetUserByID(c *gin.Context) {
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if _, ok := middleware.RequireSelfOrAdmin(c, id); !ok {
		return
	}
	u, err := h.svc.GetUserByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, u)
}

// UpdateUser godoc
// @Summary      Обновить пользователя
// @Security     BearerAuth
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id    path      int                 true  "User ID"
// @Param        body  body      UserUpdateRequest   true  "Данные"
// @Success      200   {object}  models.User
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	claims, ok := middleware.RequireSelfOrAdmin(c, id)
	if !ok {
		return
	}
	var req UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid body"})
		return
	}
	u, err := h.svc.GetUserByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	u.Login = req.Login
	if claims.IsAdmin {
		u.IsAdmin = req.IsAdmin
	} else {
		u.IsAdmin = false
	}
	if req.Password != "" {
		u.Password = req.Password
	}
	if err := h.svc.UpdateUser(u); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, u)
}

// DeleteUser godoc
// @Summary      Удалить пользователя
// @Security     BearerAuth
// @Tags         users
// @Produce      json
// @Param        id   path  int  true  "User ID"
// @Success      204  "No Content"
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	if !middleware.RequireAdmin(c) {
		return
	}
	id, ok := middleware.ParseID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteUser(id); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

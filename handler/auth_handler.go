package handler

import (
	"errors"
	"net/http"
	"time"

	"transport_card_api/jwtauth"
	"transport_card_api/middleware"
	"transport_card_api/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct { //структура AuthHandler содержит сервис пользователей
	users *service.UserService 
}

func NewAuthHandler(users *service.UserService) *AuthHandler { //создает новый AuthHandler
	return &AuthHandler{users: users} //возвращает указатель на AuthHandler
}

// Login godoc
// @Summary      Вход по логину и паролю
// @Description  Возвращает JWT. В Swagger: Authorize → введите: Bearer <token>
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      LoginRequest  true  "Логин и пароль"
// @Success      200   {object}  LoginResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest //структура LoginRequest содержит логин и пароль
	if err := c.ShouldBindJSON(&req); err != nil { //связывает тело запроса с структурой LoginRequest
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "невалидный запрос"})
		return
	}

	user, err := h.users.Authenticate(req.Login, req.Password) //аутентифицирует пользователя
	if err != nil { //если ошибка то возвращает ошибку
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "неверные учетные данные"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "внутренняя ошибка"})
		return
	}

	token, err := jwtauth.GenerateToken(user.ID, user.Login, user.IsAdmin, 24*time.Hour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "не удалось выдать токен"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{ //возвращает токен и пользователя
		Token: token,
		User: UserPublic{
			ID:      user.ID,
			Login:   user.Login,
			IsAdmin: user.IsAdmin,
		},
	})
}

// Me godoc
// @Summary      Текущий пользователь по JWT
// @Security     BearerAuth
// @Tags         auth
// @Produce      json
// @Success      200  {object}  UserPublic
// @Failure      401  {object}  ErrorResponse
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) { 
	claims, ok := middleware.ClaimsFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, UserPublic{
		ID:      claims.UserID,
		Login:   claims.Login,
		IsAdmin: claims.IsAdmin,
	})
}

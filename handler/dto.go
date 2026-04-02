package handler

// LoginRequest тело запроса входа.
type LoginRequest struct {
	Login    string `json:"login" binding:"required" example:"admin"`
	Password string `json:"password" binding:"required" example:"admin"`
}

// LoginResponse ответ с JWT и профилем.
type LoginResponse struct {
	Token string     `json:"token"`
	User  UserPublic `json:"user"`
}

// UserPublic данные пользователя без пароля.
type UserPublic struct {
	ID      int    `json:"id"`
	Login   string `json:"login"`
	IsAdmin bool   `json:"is_admin"`
}

// ErrorResponse ошибка API.
type ErrorResponse struct {
	Error string `json:"error"`
}

// UserCreateRequest создание пользователя.
type UserCreateRequest struct {
	Login    string `json:"login" binding:"required" example:"user1"`
	Password string `json:"password" binding:"required" example:"secret"`
	IsAdmin  bool   `json:"is_admin"`
}

// UserUpdateRequest обновление пользователя; пустой password — не менять.
type UserUpdateRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

// UpdateBalanceRequest новое значение баланса карты.
type UpdateBalanceRequest struct {
	Balance int `json:"balance" binding:"required" example:"1000"`
}

// AuthorizePaymentRequest авторизация платежа (терминал).
type AuthorizePaymentRequest struct {
	CardNumber string  `json:"card_number" binding:"required" example:"1001"`
	Amount     float64 `json:"amount" binding:"required" example:"50"`
}

// AuthorizePaymentResponse результат авторизации.
type AuthorizePaymentResponse struct {
	Authorized bool   `json:"authorized"`
	Message    string `json:"message,omitempty"`
}

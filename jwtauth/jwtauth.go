package jwtauth

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID  int    `json:"user_id"`
	Login   string `json:"login"`
	IsAdmin bool   `json:"is_admin"`
	jwt.RegisteredClaims
}

func Secret() string {
	s := os.Getenv("JWT_SECRET") //читает переменную окружения с ключом для подписи токенов
	if s == "" {
		return "dev-secret-change-me" //если переменная не установлена, используется дефолтное значение
	}
	return s //возвращает ключ для подписи токенов
}

func GenerateToken(userID int, login string, isAdmin bool, ttl time.Duration) (string, error) { //генерирует токен
	claims := Claims{ //структура claims содержит информацию о пользователе и время действия токена
		UserID:  userID,
		Login:   login,
		IsAdmin: isAdmin,
		RegisteredClaims: jwt.RegisteredClaims{ //дефолтный параметры токена
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	} // header - служебная инфа какой метод подписи используется
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims) //создает(объект) токен с указанным методом подписи и claims
	return t.SignedString([]byte(Secret())) // подписывает токен Header+Payload+signature где signature - хеш(HMAC-sha256) из Header+Payload и секретного ключа
}

func ParseToken(tokenString string) (*Claims, error) {
	// парсит токен передаем(строку токен, шаблон claims, функцию для проверки подписи возвращает ключ для проверки токена)
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) { // interface - любой тип
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok { // проверяет что метод подписи HMAC
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(Secret()), nil // возвращает ключ для проверки токена
	}) // возвращает токен и ошибку если токен не валид (считывает ожидаемую подпись и сравнивает с третьей частью токена)
	if err != nil {
		return nil, err // возвращает ошибку если токен не валид
	}
	claims, ok := token.Claims.(*Claims) //приведение типа claims к типу *Claims
	if !ok || !token.Valid { // проверяет что claims не nil и токен валид
		return nil, errors.New("invalid token")
	}
	return claims, nil // возвращает claims если токен валид то есть структуру с данными о пользователе и время действия токена
}

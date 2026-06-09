package handler

import (
	"net/http"
	"transport_card_api/docs"
	"transport_card_api/service"
	"transport_card_api/swaggerui"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/swag"
)

// SwaggerDocPathShort короткий путь к JSON-спеке (для логов).
const SwaggerDocPathShort = "/swagger/doc.json"

// RegisterSwaggerRoutes отдаёт OpenAPI JSON и страницу Swagger UI (без JWT).
func RegisterSwaggerRoutes(r *gin.Engine, apiV1 string) {
	swaggerDocPath := apiV1 + "/swagger/doc.json"

	serveSwaggerDoc := func(c *gin.Context) {
		doc, err := swag.ReadDoc(docs.SwaggerInfo.InstanceName()) //получение спеки
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Header("Content-Type", "application/json; charset=utf-8")
		c.String(http.StatusOK, doc)
	}
	r.GET(swaggerDocPath, serveSwaggerDoc)
	r.GET(SwaggerDocPathShort, serveSwaggerDoc)

	r.GET(apiV1+"/swagger", swaggerui.Handler(swaggerDocPath))
	r.GET(apiV1+"/swagger/", swaggerui.Handler(swaggerDocPath))
	r.GET("/swagger", swaggerui.Handler(SwaggerDocPathShort))
	r.GET("/swagger/", swaggerui.Handler(SwaggerDocPathShort))
}

// Deps сервисы для защищённых маршрутов.
type Deps struct {
	Users        *service.UserService
	Cards        *service.CardService
	Keys         *service.KeyService
	Terminals    *service.TerminalService
	Transactions *service.TransactionService
}

// RegisterProtectedRoutes CRUD и служебные методы (нужен JWT).
func RegisterProtectedRoutes(g *gin.RouterGroup, auth *AuthHandler, d *Deps) {
	//передаем группу маршрутов, обработчик авторизации и зависимости
	g.GET("/auth/me", auth.Me)

	tah := NewTerminalAPIHandler(d.Keys, d.Transactions)
	g.GET("/terminal-api/keys", tah.GetAllKeys)
	g.POST("/terminal-api/authorize", tah.AuthorizePayment)
	g.POST("/terminal-api/complete", tah.CompleteOperation)

	uh := NewUserHandler(d.Users)
	g.GET("/users", uh.GetAllUsers)
	g.POST("/users", uh.CreateUser)
	g.GET("/users/:id", uh.GetUserByID)
	g.PUT("/users/:id", uh.UpdateUser)
	g.DELETE("/users/:id", uh.DeleteUser)

	ch := NewCardHandler(d.Cards)
	g.GET("/cards", ch.GetAllCards)
	g.POST("/cards", ch.CreateCard)
	g.GET("/cards/:id", ch.GetCardByID)
	g.PUT("/cards/:id", ch.UpdateCard)
	g.PUT("/cards/:id/balance", ch.UpdateCardBalance)
	g.DELETE("/cards/:id", ch.DeleteCard)

	kh := NewKeyHandler(d.Keys)
	g.GET("/keys", kh.GetAllKeys)
	g.POST("/keys", kh.CreateKey)
	g.GET("/keys/:id", kh.GetKeyByID)
	g.PUT("/keys/:id", kh.UpdateKey)
	g.DELETE("/keys/:id", kh.DeleteKey)

	th := NewTerminalHandler(d.Terminals)
	g.GET("/terminals", th.GetAllTerminals)
	g.POST("/terminals", th.CreateTerminal)
	g.GET("/terminals/:id", th.GetTerminalByID)
	g.PUT("/terminals/:id", th.UpdateTerminal)
	g.DELETE("/terminals/:id", th.DeleteTerminal)

	txh := NewTransactionHandler(d.Transactions)
	g.GET("/transactions", txh.GetAllTransactions)
	g.POST("/transactions", txh.CreateTransaction)
	g.GET("/transactions/:id", txh.GetTransactionByID)
	g.PUT("/transactions/:id", txh.UpdateTransaction)
	g.DELETE("/transactions/:id", txh.DeleteTransaction)
}

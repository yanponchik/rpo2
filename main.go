// @title           Transport Card API
// @version         1.0
// @description     JWT: POST /api/v1/auth/login. Swagger: /api/v1/swagger (Docker: https://localhost:8888/api/v1/swagger).
// @host            localhost:8888
// @BasePath        /api/v1
//
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Формат: Bearer &lt;JWT из ответа login&gt;
package main

import (
	"log"
	"os"
	"strings"
	"transport_card_api/database"
	"transport_card_api/docs"
	"transport_card_api/handler"
	"transport_card_api/middleware"
	"transport_card_api/repository"
	"transport_card_api/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewRepository(db)
	userSvc := service.NewUserService(repo)
	cardSvc := service.NewCardService(repo)
	keySvc := service.NewKeyService(repo)
	termSvc := service.NewTerminalService(repo)
	txSvc := service.NewTransactionService(repo)

	authH := handler.NewAuthHandler(userSvc)
	deps := &handler.Deps{
		Users:        userSvc,
		Cards:        cardSvc,
		Keys:         keySvc,
		Terminals:    termSvc,
		Transactions: txSvc,
	}

	r := gin.Default() //создает новый экземпляр Gin

	corsCfg := cors.DefaultConfig() //создает новый экземпляр CorsConfig
	corsCfg.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"} //методы которые разрешены
	corsCfg.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept"} //заголовки которые разрешены
	corsCfg.ExposeHeaders = []string{"Content-Length"} 
	if o := os.Getenv("CORS_ALLOW_ORIGINS"); o != "" { //получает значение переменной окружения CORS_ALLOW_ORIGINS
		corsCfg.AllowOrigins = strings.Split(o, ",") //разделяет строку на массив
		for i := range corsCfg.AllowOrigins {
			corsCfg.AllowOrigins[i] = strings.TrimSpace(corsCfg.AllowOrigins[i]) //убирает пробелы из строки
		}
		corsCfg.AllowCredentials = true //разрешает использование credentials
	} else {
		corsCfg.AllowAllOrigins = true //разрешает все origin
	}
	r.Use(cors.New(corsCfg)) //использует CorsConfig

	if err := r.SetTrustedProxies([]string{"127.0.0.1", "::1"}); err != nil {
		log.Fatal(err)
	}

	listen := os.Getenv("LISTEN_ADDR")
	if listen == "" {
		listen = ":8081"
	}

	swaggerHost := os.Getenv("SWAGGER_HOST")
	if swaggerHost == "" {
		// По умолчанию показываем Swagger на том же порту, что слушает Gin.
		if strings.HasPrefix(listen, ":") {
			swaggerHost = "localhost" + listen
		} else {
			swaggerHost = listen
		}
	}
	swaggerScheme := os.Getenv("SWAGGER_SCHEME")
	if swaggerScheme == "" {
		swaggerScheme = "http"
	}
	docs.SwaggerInfo.Host = swaggerHost
	docs.SwaggerInfo.BasePath = "/api/v1"
	docs.SwaggerInfo.Schemes = []string{swaggerScheme}
	docs.SwaggerInfo.Title = "Transport Card API"

	const apiV1 = "/api/v1"
	handler.RegisterSwaggerRoutes(r, apiV1)

	api := r.Group(apiV1) //создает новый группу маршрутов
	api.POST("/auth/login", authH.Login)

	protected := api.Group("")
	protected.Use(middleware.JWTMiddleware())
	handler.RegisterProtectedRoutes(protected, authH, deps)

	log.Printf("listening on %s — swagger UI: %s://%s%s/swagger или %s://%s/swagger (doc: %s)",
		listen, swaggerScheme, swaggerHost, apiV1, swaggerScheme, swaggerHost, handler.SwaggerDocPathShort)
	if err := r.Run(listen); err != nil {
		log.Fatal(err)
	}
}

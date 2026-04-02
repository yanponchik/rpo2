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
	"transport_card_api/swaggerui"
	"transport_card_api/repository"
	"transport_card_api/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/swaggo/swag"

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

	r := gin.Default()

	corsCfg := cors.DefaultConfig()
	corsCfg.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	corsCfg.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept"}
	corsCfg.ExposeHeaders = []string{"Content-Length"}
	if o := os.Getenv("CORS_ALLOW_ORIGINS"); o != "" {
		corsCfg.AllowOrigins = strings.Split(o, ",")
		for i := range corsCfg.AllowOrigins {
			corsCfg.AllowOrigins[i] = strings.TrimSpace(corsCfg.AllowOrigins[i])
		}
		corsCfg.AllowCredentials = true
	} else {
		corsCfg.AllowAllOrigins = true
	}
	r.Use(cors.New(corsCfg))

	if err := r.SetTrustedProxies([]string{"127.0.0.1", "::1"}); err != nil {
		log.Fatal(err)
	}

	listen := os.Getenv("LISTEN_ADDR")
	if listen == "" {
		// Локально часто занят 8080 (другие сервисы/IDE). В Docker LISTEN_ADDR задаётся entrypoint'ом (:8080).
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
	swaggerDocPath := apiV1 + "/swagger/doc.json"
	swaggerDocPathShort := "/swagger/doc.json"

	serveSwaggerDoc := func(c *gin.Context) {
		doc, err := swag.ReadDoc(docs.SwaggerInfo.InstanceName())
		if err != nil {
			c.String(500, err.Error())
			return
		}
		c.Header("Content-Type", "application/json; charset=utf-8")
		c.String(200, doc)
	}
	r.GET(swaggerDocPath, serveSwaggerDoc)
	r.GET(swaggerDocPathShort, serveSwaggerDoc)

	r.GET(apiV1+"/swagger", swaggerui.Handler(swaggerDocPath))
	r.GET(apiV1+"/swagger/", swaggerui.Handler(swaggerDocPath))
	r.GET("/swagger", swaggerui.Handler(swaggerDocPathShort))
	r.GET("/swagger/", swaggerui.Handler(swaggerDocPathShort))

	api := r.Group(apiV1)
	api.POST("/auth/login", authH.Login)

	protected := api.Group("")
	protected.Use(middleware.JWTMiddleware())
	handler.RegisterProtectedRoutes(protected, authH, deps)

	log.Printf("listening on %s — swagger UI: %s://%s%s/swagger или %s://%s/swagger (doc: %s)",
		listen, swaggerScheme, swaggerHost, apiV1, swaggerScheme, swaggerHost, swaggerDocPathShort)
	if err := r.Run(listen); err != nil {
		log.Fatal(err)
	}
}

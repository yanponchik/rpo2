package swaggerui

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// absoluteSpecURL полный URL до JSON-спеки (учитывает прокси: X-Forwarded-Proto).
func absoluteSpecURL(c *gin.Context, docPath string) string {
	if !strings.HasPrefix(docPath, "/") {
		docPath = "/" + docPath
	}
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if p := c.GetHeader("X-Forwarded-Proto"); p != "" { //получает заголовок X-Forwarded-Proto
		scheme = strings.TrimSpace(strings.Split(p, ",")[0]) //убирает пробелы и разделяет строку на массив
	}
	host := strings.TrimSpace(strings.Split(c.GetHeader("X-Forwarded-Host"), ",")[0]) //убирает пробелы и разделяет строку на массив
	if host == "" { //если host пустой то устанавливает host из запроса
		host = c.Request.Host //устанавливает host из запроса
	}
	return scheme + "://" + host + docPath //возвращает полный URL до JSON-спеки
}

// Handler отдаёт Swagger UI (CDN). docPath — только путь к спеке, напр. "/api/v1/swagger/doc.json".
func Handler(docPath string) gin.HandlerFunc {
	const htmlHead = `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Transport Card API - Swagger UI</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
    <style>
        html { box-sizing: border-box; overflow: -moz-scrollbars-vertical; overflow-y: scroll; }
        *, *:before, *:after { box-sizing: inherit; }
        body { margin:0; padding:0; }
        .topbar { background-color: #1e3c72; padding: 10px; }
        .topbar .wrapper { display: flex; align-items: center; max-width: 1460px; margin: 0 auto; }
        .topbar .logo { color: white; font-size: 20px; font-weight: bold; text-decoration: none; }
        .topbar .logo span { color: #ffc107; }
    </style>
</head>
<body>
    <div class="topbar">
        <div class="wrapper">
            <a href="#" class="logo">Transport Card <span>API</span></a>
        </div>
    </div>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: `

	const htmlTail = `,
                dom_id: '#swagger-ui',
                deepLinking: true,
                requestInterceptor: (req) => {
                    // Allow putting just token into Swagger "Authorize" field.
                    // Server also supports both formats, but this keeps header standard.
                    const h = req.headers?.Authorization;
                    if (typeof h === 'string' && h.length > 0 && !/^Bearer\\s+/i.test(h)) {
                        req.headers.Authorization = 'Bearer ' + h;
                    }
                    return req;
                },
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIBundle.SwaggerUIStandalonePreset
                ],
                layout: "BaseLayout",
                tryItOutEnabled: true,
                persistAuthorization: true,
                displayRequestDuration: true,
                filter: true,
                defaultModelsExpandDepth: 1,
                defaultModelExpandDepth: 1,
                docExpansion: "list",
                validatorUrl: null
            });
            window.ui = ui;
        };
    </script>
</body>
</html>`

	return func(c *gin.Context) { //возвращает функцию-обработчик для Gin
		specURL, err := json.Marshal(absoluteSpecURL(c, docPath)) //маршализует URL спеки в JSON
		if err != nil { //если ошибка то возвращает ошибку
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Header("Content-Type", "text/html; charset=utf-8") //устанавливает заголовок Content-Type
		c.String(http.StatusOK, htmlHead+string(specURL)+htmlTail) //возвращает HTML-страницу с Swagger UI
	}
}

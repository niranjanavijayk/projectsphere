package server // Part of the "server" package

// Imports
import (
	_ "embed"
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"
)

//go:embed openapi.yaml
var openAPI []byte

const swaggerPage = `<!doctype html><meta charset="utf-8"><title>ProjectSphere API</title>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui.css">
<div id="ui"></div>
<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({ url: 'openapi.yaml', dom_id: '#ui' })</script>`

// Register docs
func registerDocs(r *gin.Engine) {
	// GET /openapi.yaml
	r.GET("/openapi.yaml", func(c *gin.Context) { c.Data(http.StatusOK, "application/yaml", openAPI) })

	// GET /swagger
	r.GET("/swagger", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerPage)) })
}

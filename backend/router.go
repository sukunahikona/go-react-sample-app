package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-react-sample-app/book/controller"
)

// NewRouter wires each domain's controller into the HTTP router.
// To add a new domain: add its controller as a parameter here and
// register its routes below, then add its ProviderSet to wire.Build
// in wire.go.
func NewRouter(bookController *controller.BookController) *gin.Engine {
	router := gin.Default()

	api := router.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	api.GET("/books", bookController.List)

	return router
}

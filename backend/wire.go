//go:build wireinject
// +build wireinject

package main

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"

	"go-react-sample-app/book"
)

// InitializeRouter builds the fully wired *gin.Engine for the app.
// To add a new domain: add its ProviderSet below and its controller
// as a parameter to NewRouter (see router.go).
func InitializeRouter(sqlDB *sql.DB) *gin.Engine {
	wire.Build(
		book.ProviderSet,
		NewRouter,
	)
	return nil
}

package main

import (
	"fmt"
	"log"
	"os"

	"go-react-sample-app/db"
)

func Run() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	sqlDB, err := db.Connect()
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer sqlDB.Close()

	router := InitializeRouter(sqlDB)

	log.Printf("server listening on :%s", port)
	return router.Run(":" + port)
}

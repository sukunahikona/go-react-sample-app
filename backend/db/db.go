package db

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://sampleapi:sampleapi@localhost:5432/sampleapi?sslmode=disable"
	}

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	conn.SetConnMaxLifetime(5 * time.Minute)

	var pingErr error
	for i := 0; i < 10; i++ {
		if pingErr = conn.Ping(); pingErr == nil {
			return conn, nil
		}
		time.Sleep(time.Second)
	}

	return nil, fmt.Errorf("ping db: %w", pingErr)
}

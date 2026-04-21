package repository

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func ConnectDB() error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_LOCAL_URL")
	}
	if dbURL == "" {
		return fmt.Errorf("DATABASE_URL or DATABASE_LOCAL_URL is not set")
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	DB = pool
	fmt.Println("Connected to PostgreSQL!")
	return nil
}

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}

func GetDBTime() (time.Time, error) {
	var dbTime time.Time
	// Fetch current time at Ho Chi Minh timezone
	err := DB.QueryRow(context.Background(), "SELECT current_timestamp AT TIME ZONE 'Asia/Ho_Chi_Minh'").Scan(&dbTime)
	return dbTime, err
}

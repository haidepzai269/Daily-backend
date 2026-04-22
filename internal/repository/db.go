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
	// 1. Fetch current timestamp from DB (Neon)
	err := DB.QueryRow(context.Background(), "SELECT current_timestamp").Scan(&dbTime)
	if err != nil {
		return time.Time{}, err
	}

	// 2. Explicitly convert to Vietnam Time (UTC+7)
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	return dbTime.In(loc), nil
}

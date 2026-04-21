package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbURL := os.Getenv("DATABASE_URL")
	conn, err := pgx.Connect(context.Background(), dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(context.Background())

	var email = "employee@dailyreport.com"
	var hash string
	err = conn.QueryRow(context.Background(), "SELECT password_hash FROM users WHERE email = $1", email).Scan(&hash)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Hash in DB for %s: [%s]\n", email, hash)
	fmt.Printf("Length: %d\n", len(hash))
}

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
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	conn, err := pgx.Connect(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer conn.Close(context.Background())

	fmt.Println("Connected to database. Running migrations...")

	migrationFiles := []string{
		"migrations/003_add_deleted_at.sql",
		"migrations/004_add_employees.sql",
		"migrations/005_upgrade_v3_logic.sql",
		"migrations/006_add_test_employee.sql",
	}

	for _, file := range migrationFiles {
		fmt.Printf("Executing %s...\n", file)
		content, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("Error reading %s: %v\n", file, err)
		}

		_, err = conn.Exec(context.Background(), string(content))
		if err != nil {
			log.Fatalf("Error executing %s: %v\n", file, err)
		}
		fmt.Printf("Successfully executed %s\n", file)
	}

	fmt.Println("All migrations completed successfully!")
}

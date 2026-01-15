package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set. Please define it in .env file")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("Connected to database successfully!")

	// Get all migration files
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		log.Fatal("Failed to read migration files:", err)
	}

	// Sort files by name (chronological order)
	sort.Strings(files)

	// Execute each migration
	for _, file := range files {
		fmt.Printf("Running migration: %s\n", file)

		content, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("Failed to read %s: %v", file, err)
		}

		_, err = db.Exec(string(content))
		if err != nil {
			log.Fatalf("Failed to execute %s: %v", file, err)
		}

		fmt.Printf("✓ Migration %s completed\n", file)
	}

	fmt.Println("\nAll migrations completed successfully!")
}

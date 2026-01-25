package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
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

	// Default admin credentials
	email := "admin@nyaritempat.com"
	password := "admin123"
	name := "Administrator"
	role := "admin"

	// Check if admin already exists
	var existingID int64
	err = db.QueryRow("SELECT id FROM users WHERE email = $1", email).Scan(&existingID)
	if err == nil {
		fmt.Printf("Admin user already exists with ID: %d\n", existingID)
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}

	// Insert admin user
	var userID int64
	err = db.QueryRow(`
		INSERT INTO users (email, password, name, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id
	`, email, string(hashedPassword), name, role).Scan(&userID)

	if err != nil {
		log.Fatal("Failed to create admin user:", err)
	}

	fmt.Println("\n=== Admin User Created ===")
	fmt.Printf("ID: %d\n", userID)
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Password: %s\n", password)
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Role: %s\n", role)
	fmt.Println("\nPlease change the password after first login!")
}

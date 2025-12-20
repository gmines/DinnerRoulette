package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func InitDB() {
	var err error
	// Get database connection string from environment variable or use default
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Default connection string for local development
		dsn = "root:frodo123@tcp(192.168.19.7:3306)/recipe_server"
	}

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	log.Println("Connected to the MySQL database successfully!")

	// Initialize database schema
	if err := initSchema(); err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}
}

func initSchema() error {
	// Create Ingredients table if it doesn't exist
	ingredientsTable := `
	CREATE TABLE IF NOT EXISTS Ingredients (
		ID INT AUTO_INCREMENT PRIMARY KEY,
		Name VARCHAR(255) NOT NULL,
		AddedDate DATETIME NOT NULL
	)`

	if _, err := db.Exec(ingredientsTable); err != nil {
		return err
	}

	// Create WeeklyMenus table if it doesn't exist
	weeklyMenusTable := `
	CREATE TABLE IF NOT EXISTS WeeklyMenus (
		ID INT AUTO_INCREMENT PRIMARY KEY,
		Recipes TEXT NOT NULL,
		WeekDate VARCHAR(50) NOT NULL
	)`

	if _, err := db.Exec(weeklyMenusTable); err != nil {
		return err
	}

	log.Println("Database schema initialized successfully!")
	return nil
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}

func GetDB() *sql.DB {
	return db
}

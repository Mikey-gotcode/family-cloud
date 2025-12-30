package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"family-cloud/internal/models" // Adjust this path to your project name
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var( 
	DB *gorm.DB
)

// InitDB initializes the SQLite connection and runs migrations
func InitDB() {
	// Path to the database file on your 3TB drive
	dbPath := "/mnt/storage/family_cloud.db"

	// Ensure the directory exists
	dbDir := filepath.Dir(dbPath)
	if _, err := os.Stat(dbDir); os.IsNotExist(err) {
		err := os.MkdirAll(dbDir, os.ModePerm)
		if err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}
	}

	// Open the connection
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Logs SQL queries for debugging
	})

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	fmt.Println("🚀 Database connected to:", dbPath)

	// Automatically create/update tables based on your Go structs
	err = db.AutoMigrate(
		&models.User{}, 
		&models.Media{},
	)
	
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	DB = db
}
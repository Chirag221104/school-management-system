package database

import (
	"log"

	"school-management-system/models"
)

// AutoMigrate runs automatic database migrations
// This syncs the Go models with the database schema
func AutoMigrate() error {
	log.Println("Running database migrations...")

	// AutoMigrate will create tables if they don't exist
	// and update columns if the schema has changed
	// It will NOT delete columns or tables
	err := DB.AutoMigrate(
		&models.Student{},
		&models.User{},
	)

	if err != nil {
		log.Println("❌ Migration failed:", err)
		return err
	}

	log.Println("✓ Database migration completed successfully")
	return nil
}

// Note: Since your tables already exist in MySQL, 
// AutoMigrate will just verify the schema matches your Go models.
// It won't recreate or drop existing tables.

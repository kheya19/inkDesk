package config

import (
	"fmt"
	"log"
	"os"

	"inkDesk/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=require",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	DB = db

	// UUID extension enable karo Postgres mein
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`)

	err = db.AutoMigrate(
		&models.User{},
		&models.Otp{},
		&models.RefreshToken{},
		&models.Device{},
		&models.DeviceStatus{},
		&models.DeviceConfig{},
		&models.FrameData{},
		&models.FrameEvent{},
	)

	if err != nil {
		log.Fatal("AutoMigrate failed:", err)
	}
	log.Println("Connected to Supabase postgres successfully")
}

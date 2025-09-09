package main

import (
	"database/sql"
	"log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB
var GormDB *gorm.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./verifications.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	// GORM initialization
	GormDB, err = gorm.Open(sqlite.Open("./verifications.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to open GORM database:", err)
	}

	// Auto-migrate VerificationCode model
	err = GormDB.AutoMigrate(&VerificationCode{})
	if err != nil {
		log.Fatal("Failed to migrate VerificationCode model:", err)
	}

	createTables := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE,
		phone TEXT UNIQUE,
		email_verified BOOLEAN DEFAULT 0,
		phone_verified BOOLEAN DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS verification_codes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT,
		phone TEXT,
		code TEXT,
		expires_at DATETIME
	);
	`

	_, err = DB.Exec(createTables)
	if err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	log.Println("✅ Database and tables created.")
}

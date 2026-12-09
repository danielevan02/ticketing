package database

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostGres(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed open postgres connection: %w", err)
	}

	// Ambil underlying *sql.DB bawaan Go untuk atur connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch sql.DB: %w", err)
	}

	// Best practice enterprise: selalu batasi connection pool biar DB gak jebol saat traffic tinggi
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxLifetime(time.Hour)
	
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed ping postgres: %w", err)
	}

	return db, nil
}
package database

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2/log"
	_ "github.com/lib/pq"
)

func NewPostgreSQL() (*sql.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "bananaf")
	password := getEnv("DB_PASSWORD", "banana_fr13d")
	dbname := getEnv("DB_NAME", "bnn_service")

	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatalf("❌ Failed to connect DB: %v", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("❌ Cannot ping DB: %v", err)
		return nil, err
	}

	log.Info("✅ Connected to PostgreSQL successfully!")
	return db, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

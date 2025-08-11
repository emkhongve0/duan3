package database

import (
	"database/sql"
	"e-commerce-backend/config"
	"fmt"

	_ "github.com/lib/pq" // Driver cho PostgreSQL
)

// NewPostgresDB tạo một kết nối mới đến cơ sở dữ liệu PostgreSQL.
func NewPostgresDB(cfg config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSslMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// Kiểm tra kết nối
	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
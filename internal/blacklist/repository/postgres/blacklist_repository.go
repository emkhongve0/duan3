package postgres

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/blacklist"
	"time"
)

type PostgresBlacklistRepository struct {
	DB *sql.DB
}

func NewPostgresBlacklistRepository(db *sql.DB) blacklist.Repository {
	return &PostgresBlacklistRepository{DB: db}
}

// IsBlocked kiểm tra xem một giá trị có nằm trong danh sách đen và còn hiệu lực hay không.
func (r *PostgresBlacklistRepository) IsBlocked(ctx context.Context, itemType blacklist.BlacklistType, value string) (bool, error) {
	query := `SELECT EXISTS(
                SELECT 1 FROM blacklist
                WHERE type = $1 AND value = $2 AND (expires_at IS NULL OR expires_at > $3)
              )`

	var isBlocked bool
	err := r.DB.QueryRowContext(ctx, query, itemType, value, time.Now()).Scan(&isBlocked)
	if err != nil {
		return false, err
	}

	return isBlocked, nil
}

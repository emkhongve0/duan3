package postgres

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/otp"
	"time"
)

type PostgresOTPRepository struct{ DB *sql.DB }

func NewPostgresOTPRepository(db *sql.DB) otp.Repository {
	return &PostgresOTPRepository{DB: db}
}

func (r *PostgresOTPRepository) Create(ctx context.Context, o *otp.OTP) error {
	query := `INSERT INTO otps (context, identifier, otp_hash, expires_at) VALUES ($1, $2, $3, $4)`
	_, err := r.DB.ExecContext(ctx, query, o.Context, o.Identifier, o.OTPHash, o.ExpiresAt)
	return err
}

func (r *PostgresOTPRepository) Find(ctx context.Context, context, identifier, otpHash string) (*otp.OTP, error) {
	query := `SELECT id FROM otps WHERE context = $1 AND identifier = $2 AND otp_hash = $3 AND expires_at > $4`
	var o otp.OTP
	err := r.DB.QueryRowContext(ctx, query, context, identifier, otpHash, time.Now()).Scan(&o.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Không tìm thấy, không phải lỗi
		}
		return nil, err
	}
	return &o, nil
}

func (r *PostgresOTPRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM otps WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, query, id)
	return err
}

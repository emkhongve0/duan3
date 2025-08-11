package postgres

import (
	"database/sql"
	"e-commerce-backend/internal/product"
	"e-commerce-backend/internal/user"
	"time"
)

// PostgresUserRepository triển khai UserRepository cho PostgreSQL.
type PostgresUserRepository struct {
	DB *sql.DB
}

// NewPostgresUserRepository tạo một repository mới.
func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{DB: db}
}

// Create lưu một user mới vào cơ sở dữ liệu.
func (r *PostgresUserRepository) Create(u *user.User) error {
	query := `INSERT INTO users (full_name, email, password, created_at, updated_at) 
	           VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err := r.DB.QueryRow(query, u.FullName, u.Email, u.Password, u.CreatedAt, u.UpdatedAt).Scan(&u.ID)
	return err
}

// GetByID tìm một user bằng ID.
func (r *PostgresUserRepository) GetByID(id int64) (*user.User, error) {
	query := `SELECT id, full_name, email, password, role, refresh_token, created_at, updated_at FROM users WHERE id = $1`
	var u user.User
	err := r.DB.QueryRow(query, id).Scan(&u.ID, &u.FullName, &u.Email, &u.Password, &u.Role, &u.RefreshToken, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, user.ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

// UpdateRefreshToken cập nhật refresh token cho một user.
func (r *PostgresUserRepository) UpdateRefreshToken(userID int64, refreshToken string) error {
	query := `UPDATE users SET refresh_token = $1, updated_at = $2 WHERE id = $3`
	_, err := r.DB.Exec(query, refreshToken, time.Now(), userID)
	return err
}

// GetByEmail tìm một user bằng email.
func (r *PostgresUserRepository) GetByEmail(email string) (*user.User, error) {
	query := `SELECT id, full_name, email, password, role, refresh_token, created_at, updated_at FROM users WHERE email = $1`

	var u user.User
	err := r.DB.QueryRow(query, email).Scan(&u.ID, &u.FullName, &u.Email, &u.Password, &u.Role, &u.RefreshToken, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			// Trả về lỗi của domain thay vì lỗi của DB
			return nil, user.ErrUserNotFound
		}
		return nil, err
	}

	return &u, nil
}

func (r *PostgresUserRepository) GetViewedProducts(userID int64, limit int) ([]product.Product, error) {
	query := `
        SELECT p.id, p.name -- Lấy các thông tin cơ bản
        FROM products p
        JOIN user_viewed_products uvp ON p.id = uvp.product_id
        WHERE uvp.user_id = $1
        ORDER BY uvp.viewed_at DESC
        LIMIT $2;`

	rows, err := r.DB.Query(query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []product.Product
	for rows.Next() {
		var p product.Product
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, err
		}
		// (Cần query thêm ảnh và giá nếu muốn hiển thị đầy đủ)
		products = append(products, p)
	}
	return products, nil
}

// ResetFailedAttempts đặt lại bộ đếm sau khi đăng nhập thành công.
func (r *PostgresUserRepository) ResetFailedAttempts(userID int64) error {
	query := "UPDATE users SET failed_login_attempts = 0, locked_until = NULL WHERE id = $1"
	_, err := r.DB.Exec(query, userID)
	return err
}

// HandleFailedLogin xử lý logic khi đăng nhập thất bại.
func (r *PostgresUserRepository) HandleFailedLogin(user *user.User) error {
	const maxAttempts = 5
	const lockoutDuration = 15 * time.Minute

	newAttempts := user.FailedLoginAttempts + 1
	var query string
	var err error

	if newAttempts >= maxAttempts {
		// Khóa tài khoản
		lockedUntil := time.Now().Add(lockoutDuration)
		query = "UPDATE users SET failed_login_attempts = $1, locked_until = $2 WHERE id = $3"
		_, err = r.DB.Exec(query, newAttempts, lockedUntil, user.ID)
	} else {
		// Chỉ tăng bộ đếm
		query = "UPDATE users SET failed_login_attempts = $1 WHERE id = $2"
		_, err = r.DB.Exec(query, newAttempts, user.ID)
	}
	return err
}

func (r *PostgresUserRepository) SetEmailVerified(userID int64) error {
	query := "UPDATE users SET is_email_verified = TRUE, updated_at = NOW() WHERE id = $1"
	_, err := r.DB.Exec(query, userID)
	return err
}

func (r *PostgresUserRepository) StoreVerificationToken(userID int64, tokenHash, context string, expiresAt time.Time) error {
	query := `INSERT INTO verification_tokens (user_id, token_hash, context, expires_at) VALUES ($1, $2, $3, $4)`
	_, err := r.DB.Exec(query, userID, tokenHash, context, expiresAt)
	return err
}

// FindUserByVerificationToken tìm user bằng token xác thực.
func (r *PostgresUserRepository) FindUserByVerificationToken(tokenHash, context string) (*user.User, error) { // <<< SỬA LỖI Ở ĐÂY
	query := `
		SELECT u.id, u.email, u.is_email_verified
		FROM users u
		JOIN verification_tokens vt ON u.id = vt.user_id
		WHERE vt.token_hash = $1 AND vt.context = $2 AND vt.expires_at > NOW()`

	var u user.User
	err := r.DB.QueryRow(query, tokenHash, context).Scan(&u.ID, &u.Email, &u.IsEmailVerified)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Token không hợp lệ hoặc đã hết hạn
		}
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUserRepository) DeleteVerificationToken(tokenHash string) error {
	query := `DELETE FROM verification_tokens WHERE token_hash = $1`
	_, err := r.DB.Exec(query, tokenHash)
	return err
}

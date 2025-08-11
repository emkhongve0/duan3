package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword băm mật khẩu bằng bcrypt.
// Chi phí (cost) càng cao, việc băm càng tốn thời gian nhưng càng an toàn.
// DefaultCost (10) là một giá trị tốt cho hầu hết các trường hợp.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash so sánh mật khẩu văn bản thuần với chuỗi hash.
// Trả về true nếu chúng khớp nhau.
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
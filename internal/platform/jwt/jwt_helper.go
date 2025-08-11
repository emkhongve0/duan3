package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken tạo một token mới cho người dùng.
func GenerateToken(userID int64, userRole string, secretKey string, expiresIn time.Duration) (string, error) {
	// Tạo claims (payload) cho token
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    userRole,
		"exp":     time.Now().Add(expiresIn).Unix(), // Thời gian hết hạn
		"iat":     time.Now().Unix(),                // Thời gian tạo
	}

	// Tạo token với claims và phương thức ký HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Ký token với secret key để tạo ra chuỗi token cuối cùng
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", fmt.Errorf("không thể ký token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken xác thực một chuỗi token.
// Nếu hợp lệ, nó trả về claims chứa payload của token.
func ValidateToken(tokenString string, secretKey string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Đảm bảo rằng phương thức ký là HMAC (HS256) như lúc chúng ta tạo.
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("phương thức ký không hợp lệ: %v", token.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("token không hợp lệ: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("token không hợp lệ")
}

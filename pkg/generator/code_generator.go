package generator

import (
	"math/rand"
	"strings"
	"time"
)

const (
	// Bảng ký tự để sinh mã (chỉ dùng ký tự in hoa và số để tránh nhầm lẫn)
	charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var seededRand *rand.Rand = rand.New(
	rand.NewSource(time.Now().UnixNano()))

// GenerateVoucherCode tạo ra một mã ngẫu nhiên với định dạng "PREFIX-XXXXXX".
// Ví dụ: GenerateVoucherCode("SALE", 6) -> "SALE-A5B2C1"
func GenerateVoucherCode(prefix string, length int) string {
	var sb strings.Builder

	// Thêm tiền tố (nếu có)
	if prefix != "" {
		sb.WriteString(strings.ToUpper(prefix))
		sb.WriteString("-")
	}

	// Sinh phần mã ngẫu nhiên
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	sb.Write(b)

	return sb.String()
}

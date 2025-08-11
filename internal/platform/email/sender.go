package email

import "fmt"

// Sender là interface cho việc gửi email.
// Việc dùng interface giúp chúng ta dễ dàng thay đổi nhà cung cấp dịch vụ email sau này.
type Sender interface {
	Send(to, subject, body string) error
}

// consoleSender là một implementation "giả lập", chỉ in email ra console.
// Rất hữu ích cho việc phát triển và kiểm thử mà không cần gửi email thật.
type consoleSender struct{}

// NewConsoleSender tạo một instance mới của consoleSender.
func NewConsoleSender() Sender {
	return &consoleSender{}
}

// Send in thông tin email ra console thay vì gửi thật.
func (s *consoleSender) Send(to, subject, body string) error {
	fmt.Println("========================================")
	fmt.Printf("--- GỬI EMAIL (GIẢ LẬP) ---\n")
	fmt.Printf("Đến: %s\n", to)
	fmt.Printf("Chủ đề: %s\n", subject)
	fmt.Printf("Nội dung:\n%s\n", body)
	fmt.Println("========================================")
	return nil // Luôn trả về nil vì đây là giả lập
}

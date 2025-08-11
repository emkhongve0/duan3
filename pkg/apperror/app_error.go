package apperror

import "net/http"

// AppError là struct lỗi chuẩn hóa cho toàn bộ ứng dụng.
// Nó chứa mã lỗi HTTP, thông báo cho client và lỗi gốc (nếu có).
type AppError struct {
	StatusCode int    `json:"-"` // StatusCode sẽ không được trả về trong JSON response
	Message    string `json:"message"`
	rootErr    error  `json:"-"` // Lỗi gốc để ghi log, không trả về cho client
}

// Implement aletface error để AppError được coi là một `error`.
func (e *AppError) Error() string {
	return e.Message
}

// RootError trả về lỗi gốc.
func (e *AppError) RootError() error {
	return e.rootErr
}

// NewError tạo một AppError mới.
func NewError(statusCode int, message string, rootErr error) *AppError {
	return &AppError{
		StatusCode: statusCode,
		Message:    message,
		rootErr:    rootErr,
	}
}

// Các hàm tạo lỗi nhanh
func ErrInvalidRequest(root error) *AppError {
	return NewError(http.StatusBadRequest, "Dữ liệu đầu vào không hợp lệ.", root)
}

func ErrInternal(root error) *AppError {
	return NewError(http.StatusInternalServerError, "Có lỗi xảy ra phía hệ thống.", root)
}

func ErrUnauthorized(root error) *AppError {
	return NewError(http.StatusUnauthorized, "Xác thực không thành công.", root)
}

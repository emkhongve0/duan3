package common

// ContextKey định nghĩa một kiểu riêng để tránh xung đột key trong context.
type ContextKey string

const (
	// ClaimsContextKey là key để lưu trữ claims của JWT trong context.
	ClaimsContextKey = ContextKey("claims")
)
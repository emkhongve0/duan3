package user

import (
	"e-commerce-backend/pkg/apperror"
	"net/http"
)

// Định nghĩa các lỗi cụ thể cho nghiệp vụ User
var (
	ErrEmailExisted       = apperror.NewError(http.StatusConflict, "Địa chỉ email đã tồn tại.", nil)
	ErrPasswordProcess    = apperror.NewError(http.StatusInternalServerError, "Lỗi xử lý mật khẩu.", nil)
	ErrCannotCreateUser   = apperror.NewError(http.StatusInternalServerError, "Không thể tạo người dùng.", nil)
	ErrUserNotFound       = apperror.NewError(http.StatusNotFound, "Không tìm thấy người dùng.", nil)
	ErrInvalidCredentials = apperror.NewError(http.StatusUnauthorized, "Email hoặc mật khẩu không chính xác.", nil)
	ErrAccountLocked      = apperror.NewError(http.StatusForbidden, "Tài khoản của bạn đã bị tạm khóa do nhập sai mật khẩu nhiều lần. Vui lòng thử lại sau.", nil)
)

package order

import (
	"e-commerce-backend/pkg/apperror"
	"net/http"
)

var (
	ErrOrderNotFound     = apperror.NewError(http.StatusNotFound, "Không tìm thấy đơn hàng.", nil)
	ErrCannotCreateOrder = apperror.NewError(http.StatusInternalServerError, "Không thể tạo đơn hàng.", nil)
	ErrCartIsEmpty       = apperror.NewError(http.StatusBadRequest, "Không thể tạo đơn hàng từ giỏ hàng trống.", nil)
	ErrForbidden         = apperror.NewError(http.StatusForbidden, "Bạn không có quyền thực hiện thao tác này.", nil)
	ErrCannotCancelOrder = apperror.NewError(http.StatusBadRequest, "Không thể hủy đơn hàng ở trạng thái này.", nil)
	ErrCannotReturnOrder = apperror.NewError(http.StatusBadRequest, "Không thể tạo yêu cầu trả hàng cho đơn hàng ở trạng thái này.", nil)
	ErrInvalidOTP        = apperror.NewError(http.StatusBadRequest, "Mã OTP không hợp lệ hoặc đã hết hạn.", nil)
)

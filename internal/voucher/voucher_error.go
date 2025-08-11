// File: internal/voucher/voucher_error.go
package voucher

import (
	"e-commerce-backend/pkg/apperror"
	"net/http"
)

var (
	ErrVoucherNotFound          = apperror.NewError(http.StatusNotFound, "Mã giảm giá không hợp lệ.", nil)
	ErrVoucherExpired           = apperror.NewError(http.StatusBadRequest, "Mã giảm giá đã hết hạn.", nil)
	ErrVoucherNotStarted        = apperror.NewError(http.StatusBadRequest, "Mã giảm giá chưa đến ngày sử dụng.", nil)
	ErrVoucherOutOfStock        = apperror.NewError(http.StatusBadRequest, "Mã giảm giá đã hết lượt sử dụng.", nil)
	ErrVoucherMinOrderValue     = apperror.NewError(http.StatusBadRequest, "Đơn hàng chưa đạt giá trị tối thiểu để áp dụng mã.", nil)
	ErrVoucherCodeExists        = apperror.NewError(http.StatusConflict, "Mã giảm giá này đã tồn tại.", nil)
	ErrCannotCreateVoucher      = apperror.NewError(http.StatusInternalServerError, "Không thể tạo mã giảm giá.", nil)
	ErrVoucherAlreadyUsedByUser = apperror.NewError(http.StatusBadRequest, "Bạn đã sử dụng mã giảm giá này rồi.", nil)
	ErrNoApplicableProducts     = apperror.NewError(http.StatusBadRequest, "Không có sản phẩm nào trong giỏ hàng phù hợp với mã giảm giá này.", nil)
)
